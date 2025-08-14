# Email Templates

This directory contains the email templates for the YourVideoAgent platform. Each email type has both an HTML and text version to ensure compatibility across all email clients.

## Template Structure

```
emails/
└── templates/
    ├── welcome.html
    ├── welcome.txt
    ├── email_verification.html
    ├── email_verification.txt
    ├── payment_receipt.html
    ├── payment_receipt.txt
    ├── low_credits.html
    ├── low_credits.txt
    ├── credits_purchased.html
    ├── credits_purchased.txt
    ├── admin_new_user.html
    ├── admin_new_user.txt
    ├── admin_new_subscription.html
    ├── admin_new_subscription.txt
    ├── password_reset.html
    └── password_reset.txt
```

## Template Variables

Each template uses Go's template syntax with variables passed from the EmailService. Here are the available variables for each template:

### Welcome Email
- `{{.Name}}` - User's name
- `{{.OrganizationName}}` - Organization name

### Email Verification
- `{{.Name}}` - User's name
- `{{.VerificationLink}}` - Email verification link

### Payment Receipt
- `{{.Name}}` - Customer name
- `{{.Amount}}` - Payment amount
- `{{.PlanName}}` - Subscription plan name
- `{{.Credits}}` - Credits added
- `{{.InvoiceNumber}}` - Invoice number
- `{{.Date}}` - Transaction date

### Low Credits Alert
- `{{.Name}}` - User's name
- `{{.CreditsRemaining}}` - Number of credits remaining
- `{{.PurchaseLink}}` - Link to purchase more credits

### Credits Purchased
- `{{.Name}}` - Customer name
- `{{.CreditsAdded}}` - Number of credits added
- `{{.TotalCredits}}` - Total credits after purchase
- `{{.Amount}}` - Amount paid

### Admin New User Notification
- `{{.UserName}}` - New user's name
- `{{.UserEmail}}` - New user's email
- `{{.OrganizationName}}` - User's organization
- `{{.RegistrationTime}}` - Registration timestamp

### Admin New Subscription Notification
- `{{.UserName}}` - Customer name
- `{{.OrganizationName}}` - Customer's organization
- `{{.PlanName}}` - Subscription plan
- `{{.Amount}}` - Subscription amount
- `{{.SubscriptionDate}}` - Subscription date

### Password Reset
- `{{.Name}}` - User's name
- `{{.ResetLink}}` - Password reset link

## Adding New Templates

1. Create both `.html` and `.txt` versions of your template in the `templates/` directory
2. Use the template name as the filename (e.g., `new_feature.html` and `new_feature.txt`)
3. Include a `<title>` tag in the HTML version for the email subject
4. Add template variables using Go template syntax: `{{.VariableName}}`
5. Add a corresponding method in `EmailService` to send the new email type
6. The templates are embedded at build time, so rebuild the application after making changes

## Template Best Practices

1. **Responsive Design**: HTML templates use inline CSS for better email client compatibility
2. **Fallback Content**: Always provide both HTML and text versions
3. **Subject Lines**: Include meaningful subject lines in the HTML `<title>` tag
4. **Security**: Never include sensitive data in email templates
5. **Accessibility**: Use semantic HTML and sufficient color contrast
6. **Testing**: Test templates across different email clients

## Email Client Compatibility

The templates are designed to work across major email clients including:
- Gmail (Desktop & Mobile)
- Outlook (2010+)
- Apple Mail
- Yahoo Mail
- Thunderbird

## Development

Templates are embedded using Go's `embed` package and loaded at application startup. Changes to templates require rebuilding the application.

For development, you can modify templates and rebuild the server to see changes:

```bash
cd backend
go build ./cmd/server
./server
```
