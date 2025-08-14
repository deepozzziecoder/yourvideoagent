# YourVideoAgent - Complete Setup Guide

## Overview

YourVideoAgent is now a complete enterprise-ready SaaS platform with:

✅ **Frontend Features:**
- React TypeScript application with Tailwind CSS
- Authentication system (login/register/JWT)
- Admin dashboard with organization management
- Super admin dashboard for system oversight
- Landing page with marketing content
- Pricing page with Stripe integration
- Billing management interface

✅ **Backend Features:**
- Go backend with PostgreSQL database
- JWT authentication with refresh tokens
- API key system for third-party integrations
- Stripe subscription billing system
- Multi-tenant white-label support
- AI interview analysis (Gemini integration)
- Recall.ai webhook integration
- WebSocket real-time updates

✅ **Documentation:**
- Interactive API integration guide (HTML)
- Quick start guide for developers
- Complete setup instructions

## Quick Start

### 1. Database Setup
```bash
# Install PostgreSQL and create database
createdb yourvideoagent

# Run migrations
cd backend
go run cmd/migrate/main.go
```

### 2. Backend Setup
```bash
cd backend

# Copy environment file
cp ../.env.example .env
# Edit .env with your actual API keys

# Install dependencies
go mod tidy

# Build and run
go build ./cmd/server
./server
```

### 3. Frontend Setup
```bash
cd frontend

# Install dependencies
npm install

# Create environment file
echo "VITE_API_BASE_URL=http://localhost:8080/api" > .env
echo "VITE_STRIPE_PUBLISHABLE_KEY=pk_test_your_key_here" >> .env

# Build and run
npm run build
npm run dev
```

## Required API Keys

### Stripe (for billing)
1. Sign up at https://stripe.com
2. Get your publishable and secret keys
3. Create webhook endpoint pointing to `/api/stripe/webhook`
4. Add keys to environment files

### Gemini AI (for interview analysis)
1. Get API key from Google AI Studio
2. Add to `GEMINI_API_KEY` in backend .env

### Recall.ai (for video recording)
1. Sign up at https://recall.ai
2. Get API key and add to `RECALL_AI_API_KEY`
3. Set webhook URL to your backend endpoint

## Features

### Authentication System
- JWT-based authentication with refresh tokens
- API key system for third-party integrations
- User registration and login
- Session management and logout

### Admin Dashboards
- **Organization Admin**: Manage branding, settings, users
- **Super Admin**: System-wide oversight, organization management, billing

### Billing System
- Stripe integration for subscription management
- Multiple pricing tiers (Starter, Professional, Enterprise)
- Payment method management
- Billing history and invoices
- Customer portal integration

### Multi-tenant Architecture
- White-label support with custom branding
- Organization-based isolation
- Custom domain support
- Configurable platform names and colors

### AI Features
- Interview analysis using Google Gemini
- Real-time insights during interviews
- Summary generation
- Custom analysis goals

### Integration Features
- Recall.ai for video recording and transcription
- WebSocket for real-time updates
- REST API for third-party integrations
- Webhook support for external services

## API Documentation

The platform includes comprehensive API documentation:

- **API Integration Guide**: `API_INTEGRATION_GUIDE.html`
- **Quick Start Guide**: `API_QUICK_START.html`

Open these files in a browser for interactive documentation with code examples.

## Architecture

```
Frontend (React TypeScript)
├── Authentication Context
├── Branding Context  
├── Admin Dashboard
├── Super Admin Dashboard
├── Landing Page
├── Pricing Page
└── Billing Management

Backend (Go)
├── JWT Authentication
├── Stripe Integration
├── Multi-tenant Middleware
├── AI Service (Gemini)
├── WebSocket Service
├── Recall.ai Integration
└── PostgreSQL Database
```

## Development

### Frontend Development
```bash
cd frontend
npm run dev  # Start development server
npm run build  # Build for production
```

### Backend Development  
```bash
cd backend
go run cmd/server/main.go  # Start development server
go build ./cmd/server  # Build for production
```

### Database Migrations
```bash
cd backend
go run cmd/migrate/main.go  # Run database migrations
```

## Production Deployment

1. Set `ENVIRONMENT=production` in backend .env
2. Configure production database URL
3. Set up proper CORS origins
4. Configure Stripe webhook endpoints
5. Set up SSL certificates
6. Deploy frontend static files
7. Configure reverse proxy (nginx/cloudflare)

## Support

This is a complete implementation including:
- Full authentication system
- Billing and subscription management
- Multi-tenant architecture
- AI-powered interview analysis
- Comprehensive API documentation
- Production-ready configuration

The platform is ready for customization and deployment!
