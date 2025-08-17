# Enhanced Registration Workflow Documentation

## Overview

The registration workflow has been completely redesigned to require payment upfront and create organizations automatically. This eliminates the foreign key constraint error and ensures all users have valid billing setup from day one.

## New Registration Flow

### 1. User Journey
1. **Plan Selection**: User visits registration page and sees available subscription plans
2. **Personal Details**: User provides email, password, and name
3. **Organization Setup**: User provides organization name, company size, and industry
4. **Plan Selection**: User selects subscription plan (Starter/Professional/Enterprise)
5. **Billing Cycle**: User chooses monthly or yearly billing
6. **Payment Method**: User provides payment details via Stripe Elements
7. **Billing Address**: User provides billing address
8. **Account Creation**: System processes payment and creates account

### 2. Backend Processing
1. **Validation**: Validate all required fields including payment method
2. **Stripe Customer**: Create Stripe customer with billing details
3. **Payment Method**: Attach payment method to customer
4. **Subscription**: Create Stripe subscription and charge immediately
5. **Database Transaction**: Create organization and user in single transaction
6. **Billing Records**: Record subscription transaction in credit_transactions
7. **Email Notifications**: Send welcome email and admin notifications
8. **JWT Tokens**: Return access tokens for immediate login

## API Changes

### New Endpoints
- `GET /auth/subscription-plans` - Get available subscription plans
- `POST /auth/register` - Enhanced registration with payment

### Updated Registration Request
```json
{
  // User details
  "email": "john.doe@company.com",
  "password": "SecurePassword123!",
  "name": "John Doe",
  
  // Organization details
  "organization_name": "Test Company Inc",
  "company_size": "11-50",
  "industry": "Technology",
  
  // Billing details
  "plan_slug": "professional",
  "billing_cycle": "monthly",
  
  // Payment details
  "payment_method_id": "pm_1234567890abcdef",
  "billing_address": {
    "line1": "123 Main Street",
    "line2": "Suite 100",
    "city": "San Francisco",
    "state": "CA",
    "postal_code": "94105",
    "country": "US"
  }
}
```

## Database Changes

### Organizations Table Updates
- Automatically populated with Stripe customer ID
- Subscription status set to 'active'
- Credits balance initialized with plan credits
- Billing cycle and company details recorded

### Credit System Integration
- Users start with credits based on their plan
- Subscription transactions recorded in credit_transactions table
- Automatic billing ensures continuous service

## Frontend Integration

### Stripe Elements Integration
```javascript
// 1. Get subscription plans
const plans = await fetch('/auth/subscription-plans').then(r => r.json());

// 2. Create Stripe payment method
const {paymentMethod} = await stripe.createPaymentMethod({
  type: 'card',
  card: cardElement,
  billing_details: {
    name: 'John Doe',
    email: 'john@example.com',
    address: {
      line1: '123 Main St',
      city: 'San Francisco',
      state: 'CA',
      postal_code: '94105',
      country: 'US'
    }
  }
});

// 3. Submit registration
const response = await fetch('/auth/register', {
  method: 'POST',
  headers: {'Content-Type': 'application/json'},
  body: JSON.stringify({
    email: 'john@example.com',
    password: 'password123',
    name: 'John Doe',
    organization_name: 'Test Company',
    company_size: '11-50',
    industry: 'Technology',
    plan_slug: 'professional',
    billing_cycle: 'monthly',
    payment_method_id: paymentMethod.id,
    billing_address: {
      line1: '123 Main St',
      city: 'San Francisco',
      state: 'CA',
      postal_code: '94105',
      country: 'US'
    }
  })
});
```

## Error Handling

### Payment Failures
- Stripe errors returned immediately to user
- No account creation if payment fails
- Clear error messages guide user to fix payment issues

### Database Transaction Safety
- All operations wrapped in database transaction
- Rollback ensures no partial account creation
- Stripe resources cleaned up on database failures

### Validation Errors
- Comprehensive validation of all required fields
- Clear error messages for missing or invalid data
- Frontend can validate before payment processing

## Security Considerations

### PCI Compliance
- Payment data never touches backend servers
- Stripe Elements handles sensitive card data
- Only payment method IDs stored in database

### Authentication
- JWT tokens issued immediately upon successful registration
- Users can access dashboard without additional login
- Email verification optional for immediate access

## Subscription Plans

### Available Plans
1. **Starter** - $75/month - 15 interviews, basic features
2. **Professional** - $199/month - 50 interviews, advanced features
3. **Enterprise** - $499/month - 200 interviews, premium features

### Features
- Monthly and yearly billing options
- Automatic credit allocation based on plan
- Plan upgrades/downgrades via billing portal
- Usage tracking and overage protection

## Implementation Status

### ✅ Completed
- Enhanced RegisterRequest with all required fields
- Billing service integration with auth service
- Stripe customer and subscription creation (placeholder)
- Organization creation with billing details
- Credit system integration
- Enhanced validation and error handling
- Subscription plans endpoint

### 🚧 Next Steps
1. **Stripe SDK Integration**: Replace placeholder methods with actual Stripe API calls
2. **Frontend Components**: Build registration form with Stripe Elements
3. **Email Templates**: Enhance welcome emails with subscription details
4. **Testing**: Comprehensive testing with real Stripe integration
5. **Error Recovery**: Implement Stripe webhook handling for failed payments

## Testing

### Local Development
```bash
# Build and run server
cd backend && go build ./cmd/server && ./server

# Test subscription plans endpoint
curl http://localhost:8080/auth/subscription-plans

# Test registration (with valid Stripe payment method)
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d @test_registration_data.json
```

### Integration Testing
- Test with Stripe test payment methods
- Verify organization and user creation
- Check credit allocation and billing records
- Validate email notifications

This enhanced registration workflow ensures that every user has a valid payment method and active subscription from day one, eliminating the foreign key constraint issues and providing a smooth onboarding experience.
