# YourVideoAgent Authentication Guide

This guide explains the comprehensive authentication system implemented in YourVideoAgent, including JWT tokens and API keys for programmatic access.

## Overview

YourVideoAgent supports two types of authentication:

1. **JWT Token Authentication** - For web applications and user sessions
2. **API Key Authentication** - For programmatic access and third-party integrations

## Environment Variables

Add these environment variables to your `.env` file:

```bash
# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_TOKEN_DURATION=24h
JWT_REFRESH_DURATION=168h  # 7 days

# Database (required for authentication)
DATABASE_URL=postgresql://username:password@localhost:5432/yourvideoagent_dev
```

## Database Setup

Run the authentication migration to create required tables:

```sql
-- Run the 006_auth_tables.sql migration
psql -d yourvideoagent_dev -f backend/schema/006_auth_tables.sql
```

This creates:
- `api_keys` - API key storage with permissions and usage tracking
- `user_sessions` - Refresh token management 
- `auth_audit_log` - Security audit logging

## API Endpoints

### Authentication Routes

All authentication endpoints are available at `/api/auth/`:

#### User Registration
```http
POST /api/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123",
  "full_name": "John Doe",
  "organization_id": "uuid-of-organization"
}
```

Response:
```json
{
  "user": {
    "id": "user-uuid",
    "email": "user@example.com",
    "full_name": "John Doe"
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_at": "2025-08-14T12:00:00Z"
  }
}
```

#### User Login
```http
POST /api/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

#### Token Refresh
```http
POST /api/auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

#### Logout
```http
POST /api/auth/logout
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

## Authentication Methods

### 1. JWT Token Authentication

Use the access token in the Authorization header:

```http
GET /api/interviews
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

Token payload contains:
```json
{
  "user_id": "user-uuid",
  "organization_id": "org-uuid", 
  "email": "user@example.com",
  "role": "user",
  "iat": 1692000000,
  "exp": 1692086400
}
```

### 2. API Key Authentication

Generate API keys for programmatic access:

```http
POST /api/auth/api-keys
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

{
  "name": "My Integration",
  "description": "API key for my application",
  "permissions": ["interviews:read", "interviews:write"],
  "expires_at": "2026-08-13T12:00:00Z"
}
```

Use API keys in requests:

```http
GET /api/interviews
Authorization: ApiKey yva_1234567890abcdef...
```

## Protected Routes

The following routes require authentication:

### Interview Management
- `GET /api/interviews` - List interviews
- `POST /api/interviews` - Create interview
- `GET /api/interviews/{id}` - Get interview details
- `POST /api/interviews/{id}/start` - Start interview
- `POST /api/interviews/{id}/stop` - Stop interview

### Organization Management
- `GET /api/organizations/current` - Get current organization
- `PUT /api/organizations/current` - Update organization

### Admin Routes
- `GET /api/admin/stats` - Get admin statistics
- `GET /api/admin/organizations` - List all organizations
- `POST /api/admin/organizations` - Create organization

## API Key Permissions

API keys support granular permissions:

| Permission | Description |
|------------|-------------|
| `interviews:read` | Read interview sessions and transcripts |
| `interviews:write` | Create and manage interview sessions |
| `organizations:read` | Read organization information |
| `organizations:write` | Update organization settings |
| `admin:read` | Read admin statistics |
| `admin:write` | Full admin access |

Example API key creation with specific permissions:

```json
{
  "name": "Read-only Integration",
  "description": "For analytics dashboard",
  "permissions": ["interviews:read", "organizations:read"],
  "expires_at": "2026-08-13T12:00:00Z"
}
```

## Security Features

### Password Security
- Passwords hashed using bcrypt with cost 12
- Minimum password requirements enforced
- Password reset functionality

### Token Security
- JWT tokens signed with HS256
- Configurable token expiration
- Refresh token rotation
- Secure token storage

### API Key Security
- Keys hashed before storage (only prefix visible)
- Usage tracking and rate limiting
- Scoped permissions system
- Expiration dates enforced

### Audit Logging
All authentication events are logged:
- Login attempts (success/failure)
- API key usage
- Token refresh events
- Password changes

## Integration Examples

### JavaScript/TypeScript
```typescript
// Login and store tokens
const loginResponse = await fetch('/api/auth/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    email: 'user@example.com',
    password: 'password123'
  })
});

const { tokens } = await loginResponse.json();
localStorage.setItem('access_token', tokens.access_token);

// Use token in requests
const interviewsResponse = await fetch('/api/interviews', {
  headers: {
    'Authorization': `Bearer ${localStorage.getItem('access_token')}`
  }
});
```

### Python
```python
import requests

# Login
login_response = requests.post('/api/auth/login', json={
    'email': 'user@example.com',
    'password': 'password123'
})
tokens = login_response.json()['tokens']

# Use token
headers = {'Authorization': f"Bearer {tokens['access_token']}"}
interviews = requests.get('/api/interviews', headers=headers)
```

### cURL
```bash
# Login
curl -X POST /api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Use token
curl -X GET /api/interviews \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."

# Use API key
curl -X GET /api/interviews \
  -H "Authorization: ApiKey yva_1234567890abcdef..."
```

## Development vs Production

### Development Mode
- JWT secret has default value (change in production!)
- All routes accessible without authentication for testing
- Extended token expiration for convenience

### Production Mode
- JWT secret must be set via environment variable
- Authentication required for all protected routes
- Shorter token expiration for security
- Rate limiting and additional security measures

## Troubleshooting

### Common Issues

1. **"Invalid token" errors**
   - Check token expiration
   - Verify JWT secret is consistent
   - Ensure proper Authorization header format

2. **"Authorization header required"**
   - Include `Authorization: Bearer <token>` header
   - For API keys: `Authorization: ApiKey <key>`

3. **Permission denied with API key**
   - Check API key has required permissions
   - Verify API key hasn't expired
   - Check if API key is active

### Debug Authentication
Enable debug logging to see authentication flow:
```bash
export LOG_LEVEL=debug
```

## Next Steps

1. **Frontend Integration**: Implement login/logout UI components
2. **API Key Management**: Build admin interface for API key management
3. **Role-Based Access**: Implement user roles and advanced permissions
4. **OAuth Integration**: Add Google/Microsoft OAuth providers
5. **Rate Limiting**: Implement rate limiting for API endpoints

## Security Checklist

- [ ] Change JWT secret in production
- [ ] Set appropriate token expiration times
- [ ] Enable HTTPS in production
- [ ] Implement rate limiting
- [ ] Monitor audit logs
- [ ] Regular API key rotation
- [ ] Password complexity requirements
- [ ] Account lockout policies

For more information, see the API documentation and contact the development team.
