package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"log"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/theeufj/yourvideoagent/internal/config"
	"github.com/theeufj/yourvideoagent/internal/database"
)

func mainBotPasswordCheck() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	ctx := context.Background()
	dbConfig := database.NewConfig()
	db, err := database.Connect(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Check bot configurations
	log.Println("🔍 Checking bot configurations for password issues...")

	configs, err := db.Queries.GetActiveBotConfigurations(ctx)
	if err != nil {
		log.Fatalf("Failed to get bot configurations: %v", err)
	}

	log.Printf("Found %d active bot configurations", len(configs))

	for _, config := range configs {
		log.Printf("\n📧 Bot: %s (Email: %s)", config.BotName, config.BotEmail)
		log.Printf("   Use Shared Email: %t", config.UseSharedEmail.Bool)
		log.Printf("   Shared Email Account ID Valid: %t", config.SharedEmailAccountID.Valid)

		// Check if password is valid base64
		if config.EmailPasswordEncrypted != "" {
			log.Printf("   Password encrypted: %s", config.EmailPasswordEncrypted[:min(20, len(config.EmailPasswordEncrypted))]+"...")

			if _, err := base64.StdEncoding.DecodeString(config.EmailPasswordEncrypted); err != nil {
				log.Printf("   ❌ Invalid base64 password: %v", err)

				// Check if it's plain text that needs encryption
				if len(config.EmailPasswordEncrypted) < 50 && !isBase64(config.EmailPasswordEncrypted) {
					log.Printf("   🔧 Attempting to encrypt plain text password...")

					encrypted, err := encryptPassword(config.EmailPasswordEncrypted, cfg.Email.EncryptionKey)
					if err != nil {
						log.Printf("   ❌ Failed to encrypt password: %v", err)
						continue
					}

					log.Printf("   ✅ Successfully encrypted password: %s", encrypted[:20]+"...")

					// Ask user if they want to update
					fmt.Printf("   Update password for %s? (y/N): ", config.BotName)
					var response string
					fmt.Scanln(&response)

					if response == "y" || response == "Y" {
						// Update the password in database
						_, err = db.Pool.Exec(ctx,
							"UPDATE bot_configurations SET email_password_encrypted = $1 WHERE id = $2",
							encrypted, config.ID)
						if err != nil {
							log.Printf("   ❌ Failed to update password: %v", err)
						} else {
							log.Printf("   ✅ Password updated successfully")
						}
					}
				}
			} else {
				log.Printf("   ✅ Password is valid base64")

				// Try to decrypt it to verify
				if decrypted, err := decryptPassword(config.EmailPasswordEncrypted, cfg.Email.EncryptionKey); err != nil {
					log.Printf("   ❌ Failed to decrypt: %v", err)
				} else {
					log.Printf("   ✅ Password decrypts successfully (length: %d)", len(decrypted))
				}
			}
		} else {
			log.Printf("   ⚠️  No password set")
		}
	}

	// Check shared email accounts
	log.Println("\n🔍 Checking shared email accounts...")

	// Get organization IDs first
	orgs, err := db.Pool.Query(ctx, "SELECT DISTINCT organization_id FROM shared_email_accounts WHERE is_active = true")
	if err != nil {
		log.Printf("Failed to get organizations: %v", err)
		return
	}
	defer orgs.Close()

	sharedAccountCount := 0
	for orgs.Next() {
		var orgID []byte
		if err := orgs.Scan(&orgID); err != nil {
			continue
		}

		var pgOrgID pgtype.UUID
		copy(pgOrgID.Bytes[:], orgID)
		pgOrgID.Valid = true

		accounts, err := db.Queries.GetSharedEmailAccountsByOrgID(ctx, pgOrgID)
		if err != nil {
			log.Printf("Failed to get shared accounts for org: %v", err)
			continue
		}

		for _, account := range accounts {
			sharedAccountCount++
			log.Printf("\n📧 Shared Account: %s", account.EmailAddress)
			log.Printf("   Active: %t", account.IsActive)

			if _, err := base64.StdEncoding.DecodeString(account.EmailPasswordEncrypted); err != nil {
				log.Printf("   ❌ Invalid base64 password: %v", err)
			} else {
				log.Printf("   ✅ Password is valid base64")
			}
		}
	}

	log.Printf("Found %d shared email accounts total", sharedAccountCount)
}

func isBase64(s string) bool {
	_, err := base64.StdEncoding.DecodeString(s)
	return err == nil
}

func encryptPassword(password, encryptionKey string) (string, error) {
	key := []byte(encryptionKey)

	// Ensure key is 32 bytes for AES-256
	if len(key) < 32 {
		key = append(key, make([]byte, 32-len(key))...)
	} else if len(key) > 32 {
		key = key[:32]
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(password), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func decryptPassword(encryptedPassword, encryptionKey string) (string, error) {
	key := []byte(encryptionKey)

	// Ensure key is 32 bytes for AES-256
	if len(key) < 32 {
		key = append(key, make([]byte, 32-len(key))...)
	} else if len(key) > 32 {
		key = key[:32]
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encryptedPassword)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
