# White-Label Bot Email System Implementation Guide

## Overview

This guide covers the implementation of the white-label bot email system that allows organizations to configure their own branded bot email addresses for automatic meeting detection and session creation.

## Architecture Components

### 1. Database Schema

The bot email system uses three main tables:

- **bot_configurations**: Stores bot email settings and credentials
- **email_monitoring_logs**: Tracks all processed emails and meeting detection
- **meeting_type_patterns**: Configurable patterns for detecting meeting types

Key features:
- AES-256 encryption for email passwords
- Multi-provider support (Gmail, Outlook, IMAP, Exchange)
- Configurable meeting detection patterns
- Health monitoring and error tracking

### 2. Email Monitoring Service

The `EmailMonitoringService` handles:
- Periodic email checking for all active bots
- IMAP/POP3 connections to email providers
- Meeting URL extraction and classification
- Automatic session creation for detected meetings

### 3. Bot Configuration API

RESTful endpoints for managing bot configurations:
- `POST /api/organizations/bot-config` - Create bot configuration
- `GET /api/organizations/bot-config` - Get current configuration
- `PUT /api/organizations/bot-config` - Update configuration
- `DELETE /api/organizations/bot-config` - Remove configuration
- `POST /api/organizations/bot-config/test` - Test email connection
- `GET /api/organizations/bot-config/stats` - Get email processing stats

## Implementation Steps

### Phase 1: Database Setup

1. **Run Database Migrations**
   ```bash
   # Apply bot configuration schema
   psql -d yourvideoagent -f backend/schema/010_bot_configurations.sql
   ```

2. **Update Organization Features**
   ```sql
   -- Enable bot email for paid plans
   UPDATE subscription_plans 
   SET features = features || '["Bot email configuration"]'
   WHERE slug IN ('professional', 'enterprise');
   ```

### Phase 2: Backend Services

1. **Email Monitoring Service**
   - Implement IMAP/POP3 connections
   - Add email parsing and meeting detection
   - Set up background processing worker
   - Implement encryption/decryption for passwords

2. **Bot Configuration Handler**
   - Add validation for email settings
   - Implement CRUD operations for bot configs
   - Add connection testing functionality
   - Set up email statistics endpoints

3. **Update Server Routes**
   ```go
   // Add to server.go
   botHandler := handlers.NewBotConfigurationHandler()
   
   // Protected routes requiring organization membership
   orgRoutes := r.PathPrefix("/api/organizations").Subrouter()
   orgRoutes.Use(middleware.RequireOrganization)
   
   orgRoutes.HandleFunc("/bot-config", botHandler.CreateBotConfiguration).Methods("POST")
   orgRoutes.HandleFunc("/bot-config", botHandler.GetBotConfiguration).Methods("GET")
   orgRoutes.HandleFunc("/bot-config", botHandler.UpdateBotConfiguration).Methods("PUT")
   orgRoutes.HandleFunc("/bot-config", botHandler.DeleteBotConfiguration).Methods("DELETE")
   orgRoutes.HandleFunc("/bot-config/test", botHandler.TestBotConnection).Methods("POST")
   orgRoutes.HandleFunc("/bot-config/stats", botHandler.GetEmailStats).Methods("GET")
   orgRoutes.HandleFunc("/bot-config/logs", botHandler.GetEmailLogs).Methods("GET")
   ```

### Phase 3: Frontend Implementation

1. **Bot Configuration Page**
   ```typescript
   // Create src/pages/BotConfigurationPage.tsx
   interface BotConfig {
     botEmail: string;
     botName: string;
     emailProvider: 'gmail' | 'outlook' | 'imap' | 'exchange';
     emailUsername: string;
     emailPassword: string;
     imapHost?: string;
     imapPort?: number;
     autoJoinMeetings: boolean;
     meetingUrlPatterns: string[];
     subjectKeywords: string[];
   }
   ```

2. **Email Provider Setup Wizards**
   - Gmail: OAuth flow and app password setup
   - Outlook: Microsoft Graph API setup
   - IMAP: Manual server configuration
   - Exchange: Exchange Web Services setup

3. **Monitoring Dashboard**
   - Email processing statistics
   - Meeting detection logs
   - Bot health status
   - Connection test results

### Phase 4: Email Provider Integration

1. **Gmail Integration**
   ```go
   // Implement Gmail API client
   type GmailService struct {
     client *gmail.Service
   }
   
   func (g *GmailService) FetchNewEmails(config BotConfiguration) ([]ParsedEmail, error) {
     // Use Gmail API to fetch emails
   }
   ```

2. **IMAP Implementation**
   ```go
   // Add go-imap dependency
   go get github.com/emersion/go-imap
   go get github.com/emersion/go-imap/client
   ```

3. **Password Encryption**
   ```go
   // Implement AES-256 encryption
   func EncryptPassword(password, key string) (string, error) {
     // AES-256-GCM encryption
   }
   
   func DecryptPassword(encrypted, key string) (string, error) {
     // AES-256-GCM decryption
   }
   ```

## Configuration Examples

### Gmail Setup

```json
{
  "bot_email": "ai-assistant@company.com",
  "bot_name": "Company AI Assistant",
  "email_provider": "gmail",
  "email_username": "ai-assistant@company.com",
  "email_password": "app_password_here",
  "auto_join_meetings": true,
  "subject_keywords": ["meeting", "call", "sync", "standup"],
  "meeting_url_patterns": [
    "https://meet\\.google\\.com/[a-z-]+",
    "https://.*\\.zoom\\.us/j/[0-9]+"
  ]
}
```

### Custom IMAP Setup

```json
{
  "bot_email": "meetings@company.com", 
  "bot_name": "Company Meeting Bot",
  "email_provider": "imap",
  "email_username": "meetings@company.com",
  "email_password": "encrypted_password",
  "imap_host": "mail.company.com",
  "imap_port": 993,
  "imap_use_ssl": true,
  "smtp_host": "mail.company.com",
  "smtp_port": 587,
  "smtp_use_starttls": true
}
```

## Security Considerations

### 1. Password Encryption
- All email passwords stored with AES-256 encryption
- Encryption keys stored in environment variables
- Key rotation capability for enhanced security

### 2. Email Access Control
- Bot email addresses isolated per organization
- No cross-organization access to email data
- Audit logging for all email processing activities

### 3. Meeting URL Validation
- Whitelist of allowed meeting platforms
- URL pattern validation to prevent malicious links
- Configurable meeting detection rules per organization

## Meeting Detection Algorithm

### 1. Email Filtering
```
1. Check subject line for meeting keywords
2. Verify sender is not blacklisted
3. Look for meeting URLs in email body
4. Parse calendar invite attachments
5. Extract meeting time information
```

### 2. Meeting Type Classification
```
Interview Keywords: ["interview", "candidate", "hiring", "screening"]
→ Analysis Goals: ["communication_assessment", "technical_competency"]

Sales Keywords: ["demo", "sales", "proposal", "client"]
→ Analysis Goals: ["rapport_building", "objection_handling"]

Team Keywords: ["standup", "sync", "team", "scrum"]
→ Analysis Goals: ["collaboration_effectiveness", "participation_levels"]
```

### 3. Session Creation
```
1. Create session record with detected meeting type
2. Set analysis goals based on meeting classification
3. Schedule bot to join meeting at specified time
4. Configure AI analysis parameters
5. Send confirmation to organization
```

## Monitoring and Analytics

### 1. Email Processing Metrics
- Emails processed per day/week/month
- Meeting detection rate
- Session creation success rate
- Email provider connection health

### 2. Bot Performance Tracking
- Average email processing time
- Meeting join success rate
- Analysis completion rate
- Error frequency and types

### 3. Organization Insights
- Most common meeting types
- Peak meeting times
- Analysis goal effectiveness
- Bot utilization statistics

## Deployment Checklist

### Environment Variables
```bash
# Email encryption
EMAIL_ENCRYPTION_KEY=your-32-byte-encryption-key

# Email monitoring
EMAIL_CHECK_INTERVAL=60 # seconds
MAX_CONCURRENT_BOTS=10

# Provider API keys (if using OAuth)
GMAIL_CLIENT_ID=your-gmail-client-id
GMAIL_CLIENT_SECRET=your-gmail-client-secret
MICROSOFT_CLIENT_ID=your-microsoft-client-id
MICROSOFT_CLIENT_SECRET=your-microsoft-client-secret
```

### Production Setup
1. **Email Service Worker**
   - Deploy as separate service or background job
   - Configure auto-restart on failure
   - Set up monitoring and alerting

2. **Database Performance**
   - Index optimization for email queries
   - Regular cleanup of old email logs
   - Connection pooling for high volume

3. **Security Hardening**
   - Rate limiting for bot configuration API
   - Input validation and sanitization
   - Audit logging for all bot operations

## Testing Strategy

### 1. Unit Tests
- Email parsing and meeting detection
- Encryption/decryption functions
- Meeting type classification logic

### 2. Integration Tests
- Email provider connections
- Database operations
- API endpoint functionality

### 3. End-to-End Tests
- Complete meeting detection flow
- Session creation and bot joining
- Multi-organization isolation

## Troubleshooting Guide

### Common Issues

1. **Email Connection Failures**
   - Check IMAP/SMTP credentials
   - Verify firewall settings
   - Test with email provider tools

2. **Meeting Detection Issues**
   - Review meeting URL patterns
   - Check subject keyword configuration
   - Analyze email parsing logs

3. **Performance Problems**
   - Monitor email check intervals
   - Optimize database queries
   - Scale email monitoring workers

### Debugging Tools

1. **Bot Health Dashboard**
   - Real-time connection status
   - Recent error logs
   - Performance metrics

2. **Email Processing Logs**
   - Detailed parsing results
   - Meeting detection decisions
   - Session creation outcomes

3. **API Testing Interface**
   - Test email connections
   - Validate configurations
   - Debug meeting detection

This implementation provides a comprehensive white-label bot email system that enables organizations to use their own branded email addresses for automatic meeting detection and AI analysis.
