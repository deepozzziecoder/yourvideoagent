package database

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
)

func setupTestDB(t *testing.T) *DB {
	// Skip if not running integration tests
	if testing.Short() {
		t.Skip("Skipping database integration tests")
	}

	// Set test environment variables
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "joshtheeuf")
	os.Setenv("DB_PASSWORD", "")
	os.Setenv("DB_NAME", "yourvideoagent_test")
	os.Setenv("DB_SSLMODE", "disable")

	config := NewConfig()
	ctx := context.Background()

	database, err := Connect(ctx, config)
	require.NoError(t, err)

	// Clean up any existing test data
	cleanupTestData(t, database)

	return database
}

func cleanupTestData(t *testing.T, database *DB) {
	ctx := context.Background()

	// Clean up in reverse order of dependencies
	_, err := database.Exec(ctx, "DELETE FROM interview_reports")
	require.NoError(t, err)

	_, err = database.Exec(ctx, "DELETE FROM interview_insights")
	require.NoError(t, err)

	_, err = database.Exec(ctx, "DELETE FROM interview_transcripts")
	require.NoError(t, err)

	_, err = database.Exec(ctx, "DELETE FROM interview_sessions")
	require.NoError(t, err)

	_, err = database.Exec(ctx, "DELETE FROM users")
	require.NoError(t, err)

	_, err = database.Exec(ctx, "DELETE FROM organizations")
	require.NoError(t, err)
}

func TestDatabaseConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping database integration tests")
	}

	// Set test environment variables
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "joshtheeuf")
	os.Setenv("DB_PASSWORD", "")
	os.Setenv("DB_NAME", "yourvideoagent_test")
	os.Setenv("DB_SSLMODE", "disable")

	config := NewConfig()
	ctx := context.Background()

	database, err := Connect(ctx, config)
	require.NoError(t, err)
	defer database.Close()

	// Test health check
	err = database.Health(ctx)
	assert.NoError(t, err)
}

func TestOrganizationOperations(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	ctx := context.Background()
	orgID := uuid.New()

	t.Run("CreateOrganization", func(t *testing.T) {
		params := db.CreateOrganizationParams{
			ID:                      pgtype.UUID{Bytes: orgID, Valid: true},
			Name:                    "Test Organization",
			Slug:                    "test-org",
			Domain:                  pgtype.Text{String: "test.example.com", Valid: true},
			Subdomain:               pgtype.Text{String: "test", Valid: true},
			BrandName:               pgtype.Text{String: "Test Brand", Valid: true},
			LogoUrl:                 pgtype.Text{String: "https://example.com/logo.png", Valid: true},
			PrimaryColor:            pgtype.Text{String: "#3B82F6", Valid: true},
			SecondaryColor:          pgtype.Text{String: "#1E40AF", Valid: true},
			CustomCss:               pgtype.Text{String: "body { font-family: Arial; }", Valid: true},
			PlanType:                pgtype.Text{String: "pro", Valid: true},
			MaxMonthlyInterviews:    pgtype.Int4{Int32: 100, Valid: true},
			InterviewsUsedThisMonth: pgtype.Int4{Int32: 0, Valid: true},
			IsActive:                pgtype.Bool{Bool: true, Valid: true},
			TrialEndsAt:             pgtype.Timestamptz{},
		}

		org, err := database.Queries.CreateOrganization(ctx, params)
		require.NoError(t, err)

		assert.Equal(t, orgID, uuid.UUID(org.ID.Bytes))
		assert.Equal(t, "Test Organization", org.Name)
		assert.Equal(t, "test-org", org.Slug)
		assert.Equal(t, "test.example.com", org.Domain.String)
		assert.Equal(t, "pro", org.PlanType.String)
		assert.Equal(t, int32(100), org.MaxMonthlyInterviews.Int32)
		assert.True(t, org.IsActive.Bool)
	})

	t.Run("GetOrganizationByID", func(t *testing.T) {
		org, err := database.Queries.GetOrganizationByID(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
		require.NoError(t, err)

		assert.Equal(t, orgID, uuid.UUID(org.ID.Bytes))
		assert.Equal(t, "Test Organization", org.Name)
	})

	t.Run("GetOrganizationBySlug", func(t *testing.T) {
		org, err := database.Queries.GetOrganizationBySlug(ctx, "test-org")
		require.NoError(t, err)

		assert.Equal(t, orgID, uuid.UUID(org.ID.Bytes))
		assert.Equal(t, "test-org", org.Slug)
	})

	t.Run("UpdateOrganization", func(t *testing.T) {
		params := db.UpdateOrganizationParams{
			ID:                      pgtype.UUID{Bytes: orgID, Valid: true},
			Name:                    "Updated Organization",
			Slug:                    "test-org",
			Domain:                  pgtype.Text{String: "updated.example.com", Valid: true},
			Subdomain:               pgtype.Text{String: "updated", Valid: true},
			BrandName:               pgtype.Text{String: "Updated Brand", Valid: true},
			LogoUrl:                 pgtype.Text{String: "https://example.com/new-logo.png", Valid: true},
			PrimaryColor:            pgtype.Text{String: "#4F46E5", Valid: true},
			SecondaryColor:          pgtype.Text{String: "#3730A3", Valid: true},
			CustomCss:               pgtype.Text{String: "body { font-family: Inter; }", Valid: true},
			PlanType:                pgtype.Text{String: "enterprise", Valid: true},
			MaxMonthlyInterviews:    pgtype.Int4{Int32: 500, Valid: true},
			InterviewsUsedThisMonth: pgtype.Int4{Int32: 5, Valid: true},
			IsActive:                pgtype.Bool{Bool: true, Valid: true},
			TrialEndsAt:             pgtype.Timestamptz{},
		}

		org, err := database.Queries.UpdateOrganization(ctx, params)
		require.NoError(t, err)

		assert.Equal(t, "Updated Organization", org.Name)
		assert.Equal(t, "updated.example.com", org.Domain.String)
		assert.Equal(t, "enterprise", org.PlanType.String)
		assert.Equal(t, int32(500), org.MaxMonthlyInterviews.Int32)
	})

	t.Run("IncrementInterviewCount", func(t *testing.T) {
		success, err := database.Queries.IncrementOrganizationInterviewCount(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
		require.NoError(t, err)
		assert.True(t, success)

		// Verify the count was incremented
		org, err := database.Queries.GetOrganizationByID(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
		require.NoError(t, err)
		assert.Equal(t, int32(6), org.InterviewsUsedThisMonth.Int32) // Was 5, now should be 6
	})

	t.Run("ListOrganizations", func(t *testing.T) {
		params := db.ListOrganizationsParams{
			Limit:  10,
			Offset: 0,
		}

		orgs, err := database.Queries.ListOrganizations(ctx, params)
		require.NoError(t, err)
		assert.Len(t, orgs, 1)
		assert.Equal(t, orgID, uuid.UUID(orgs[0].ID.Bytes))
	})
}

func TestUserOperations(t *testing.T) {
	database := setupTestDB(t)
	defer database.Close()

	ctx := context.Background()
	orgID := uuid.New()
	userID := uuid.New()

	// First create an organization
	orgParams := db.CreateOrganizationParams{
		ID:                      pgtype.UUID{Bytes: orgID, Valid: true},
		Name:                    "Test User Org",
		Slug:                    "test-user-org",
		Domain:                  pgtype.Text{String: "usertest.example.com", Valid: true},
		PrimaryColor:            pgtype.Text{String: "#3B82F6", Valid: true},
		SecondaryColor:          pgtype.Text{String: "#1E40AF", Valid: true},
		PlanType:                pgtype.Text{String: "basic", Valid: true},
		MaxMonthlyInterviews:    pgtype.Int4{Int32: 50, Valid: true},
		InterviewsUsedThisMonth: pgtype.Int4{Int32: 0, Valid: true},
		IsActive:                pgtype.Bool{Bool: true, Valid: true},
		TrialEndsAt:             pgtype.Timestamptz{},
	}

	_, err := database.Queries.CreateOrganization(ctx, orgParams)
	require.NoError(t, err)

	t.Run("CreateUser", func(t *testing.T) {
		params := db.CreateUserParams{
			ID:                     pgtype.UUID{Bytes: userID, Valid: true},
			OrganizationID:         pgtype.UUID{Bytes: orgID, Valid: true},
			Email:                  "test@example.com",
			PasswordHash:           pgtype.Text{String: "hashedpassword", Valid: true},
			Name:                   "Test User",
			Role:                   pgtype.Text{String: "admin", Valid: true},
			EmailVerified:          pgtype.Bool{Bool: true, Valid: true},
			EmailVerificationToken: pgtype.Text{},
			PasswordResetToken:     pgtype.Text{},
			PasswordResetExpires:   pgtype.Timestamptz{},
			Preferences:            []byte(`{"theme": "dark"}`),
			IsActive:               pgtype.Bool{Bool: true, Valid: true},
			LastLoginAt:            pgtype.Timestamptz{},
		}

		user, err := database.Queries.CreateUser(ctx, params)
		require.NoError(t, err)

		assert.Equal(t, userID, uuid.UUID(user.ID.Bytes))
		assert.Equal(t, orgID, uuid.UUID(user.OrganizationID.Bytes))
		assert.Equal(t, "test@example.com", user.Email)
		assert.Equal(t, "Test User", user.Name)
		assert.Equal(t, "admin", user.Role.String)
		assert.True(t, user.EmailVerified.Bool)
		assert.True(t, user.IsActive.Bool)
	})

	t.Run("GetUserByID", func(t *testing.T) {
		user, err := database.Queries.GetUserByID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
		require.NoError(t, err)

		assert.Equal(t, userID, uuid.UUID(user.ID.Bytes))
		assert.Equal(t, "test@example.com", user.Email)
	})

	t.Run("GetUserByEmail", func(t *testing.T) {
		user, err := database.Queries.GetUserByEmail(ctx, "test@example.com")
		require.NoError(t, err)

		assert.Equal(t, userID, uuid.UUID(user.ID.Bytes))
		assert.Equal(t, "test@example.com", user.Email)
	})

	t.Run("UpdateUserLastLogin", func(t *testing.T) {
		user, err := database.Queries.UpdateUserLastLogin(ctx, pgtype.UUID{Bytes: userID, Valid: true})
		require.NoError(t, err)

		assert.Equal(t, userID, uuid.UUID(user.ID.Bytes))
		assert.True(t, user.LastLoginAt.Valid)
		assert.WithinDuration(t, time.Now(), user.LastLoginAt.Time, time.Minute)
	})
}

func TestConfig(t *testing.T) {
	// Test with environment variables
	os.Setenv("DB_HOST", "testhost")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "testuser")
	os.Setenv("DB_PASSWORD", "testpass")
	os.Setenv("DB_NAME", "testdb")
	os.Setenv("DB_SSLMODE", "require")
	os.Setenv("DB_MAX_OPEN_CONNS", "30")
	os.Setenv("DB_MAX_IDLE_CONNS", "15")
	os.Setenv("DB_CONN_MAX_LIFETIME", "10m")

	config := NewConfig()

	assert.Equal(t, "testhost", config.Host)
	assert.Equal(t, 5433, config.Port)
	assert.Equal(t, "testuser", config.User)
	assert.Equal(t, "testpass", config.Password)
	assert.Equal(t, "testdb", config.DBName)
	assert.Equal(t, "require", config.SSLMode)
	assert.Equal(t, 30, config.MaxOpenConns)
	assert.Equal(t, 15, config.MaxIdleConns)
	assert.Equal(t, 10*time.Minute, config.ConnMaxLifetime)

	// Clean up
	os.Unsetenv("DB_HOST")
	os.Unsetenv("DB_PORT")
	os.Unsetenv("DB_USER")
	os.Unsetenv("DB_PASSWORD")
	os.Unsetenv("DB_NAME")
	os.Unsetenv("DB_SSLMODE")
	os.Unsetenv("DB_MAX_OPEN_CONNS")
	os.Unsetenv("DB_MAX_IDLE_CONNS")
	os.Unsetenv("DB_CONN_MAX_LIFETIME")

	// Test with defaults
	defaultConfig := NewConfig()
	assert.Equal(t, "localhost", defaultConfig.Host)
	assert.Equal(t, 5432, defaultConfig.Port)
	assert.Equal(t, "postgres", defaultConfig.User)
	assert.Equal(t, "", defaultConfig.Password)
	assert.Equal(t, "yourvideoagent", defaultConfig.DBName)
	assert.Equal(t, "disable", defaultConfig.SSLMode)
}
