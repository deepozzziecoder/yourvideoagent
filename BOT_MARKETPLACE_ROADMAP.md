# Bot Marketplace & Organization Templates Roadmap

## Overview

This document outlines the roadmap for extending YourVideoAgent to support organization-specific bot templates and a marketplace where organizations can sell their custom bot templates to other users.

## Current Architecture

### Existing Template System
- **Global Templates**: System-wide bot templates in `bot_templates` table
- **Organization Bots**: Instance-specific `bot_configurations` created from templates
- **Template Flow**: `Global Template → Organization Bot Instance`

```sql
-- Current Structure
bot_templates (global)
├── id (UUID)
├── template_name
├── bot_purpose
├── default_system_prompt
└── is_active

bot_configurations (org-specific instances)
├── id (UUID)
├── organization_id (references organizations)
├── bot_email
├── bot_name
└── created_from_template_id (future field)
```

## Proposed Marketplace Architecture

### 1. Organization-Owned Templates

#### Database Schema Extensions

```sql
-- Enhanced bot_templates table
ALTER TABLE bot_templates ADD COLUMN organization_id UUID REFERENCES organizations(id);
ALTER TABLE bot_templates ADD COLUMN is_public BOOLEAN DEFAULT false;
ALTER TABLE bot_templates ADD COLUMN is_marketplace BOOLEAN DEFAULT false;
ALTER TABLE bot_templates ADD COLUMN price_cents INTEGER DEFAULT 0;
ALTER TABLE bot_templates ADD COLUMN marketplace_category VARCHAR(100);
ALTER TABLE bot_templates ADD COLUMN download_count INTEGER DEFAULT 0;
ALTER TABLE bot_templates ADD COLUMN rating_average DECIMAL(2,1);
ALTER TABLE bot_templates ADD COLUMN created_by_user_id UUID REFERENCES users(id);

-- Template marketplace metadata
CREATE TABLE template_marketplace_info (
    template_id UUID PRIMARY KEY REFERENCES bot_templates(id) ON DELETE CASCADE,
    short_description TEXT NOT NULL,
    long_description TEXT,
    preview_images TEXT[], -- Array of image URLs
    demo_video_url TEXT,
    tags TEXT[],
    use_cases TEXT[],
    industries TEXT[],
    complexity_level VARCHAR(20) CHECK (complexity_level IN ('beginner', 'intermediate', 'advanced')),
    setup_instructions TEXT,
    support_email VARCHAR(255),
    documentation_url TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Template purchases/downloads
CREATE TABLE template_purchases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES bot_templates(id),
    buyer_organization_id UUID NOT NULL REFERENCES organizations(id),
    purchased_by_user_id UUID NOT NULL REFERENCES users(id),
    price_paid_cents INTEGER NOT NULL,
    purchase_date TIMESTAMP DEFAULT NOW(),
    stripe_payment_intent_id VARCHAR(255),
    UNIQUE(template_id, buyer_organization_id)
);

-- Template ratings and reviews
CREATE TABLE template_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES bot_templates(id),
    reviewer_organization_id UUID NOT NULL REFERENCES organizations(id),
    reviewer_user_id UUID NOT NULL REFERENCES users(id),
    rating INTEGER CHECK (rating >= 1 AND rating <= 5),
    review_text TEXT,
    is_verified_purchase BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(template_id, reviewer_organization_id)
);

-- Template categories for organization
CREATE TABLE template_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    icon VARCHAR(50),
    sort_order INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true
);
```

### 2. Template Ownership Levels

#### Template Visibility Matrix
| Template Type | Visible To | Can Use | Can Modify |
|---------------|------------|---------|------------|
| **System Global** | Everyone | Everyone | Admin Only |
| **Organization Private** | Org Members | Org Members | Org Members |
| **Organization Public** | Everyone | Everyone | Owner Org |
| **Marketplace Paid** | Everyone | Purchasers | Owner Org |
| **Marketplace Free** | Everyone | Everyone | Owner Org |

### 3. API Extensions

#### Template Management APIs

```typescript
// Organization template management
POST   /api/organizations/templates                    // Create org template
GET    /api/organizations/templates                    // List org templates  
PUT    /api/organizations/templates/:id                // Update org template
DELETE /api/organizations/templates/:id                // Delete org template
POST   /api/organizations/templates/:id/publish       // Publish to marketplace

// Marketplace APIs
GET    /api/marketplace/templates                      // Browse marketplace
GET    /api/marketplace/templates/:id                  // Get template details
POST   /api/marketplace/templates/:id/purchase        // Purchase template
GET    /api/marketplace/categories                     // Get categories
GET    /api/marketplace/templates/search               // Search templates
POST   /api/marketplace/templates/:id/review          // Add review

// Analytics for template creators
GET    /api/organizations/templates/:id/analytics      // Download stats, revenue
GET    /api/organizations/marketplace/earnings         // Total earnings summary
```

#### Template Creation Workflow

```typescript
interface OrganizationTemplate {
  // Basic template info
  template_name: string;
  template_description: string;
  bot_purpose: string;
  
  // Configuration
  default_system_prompt: string;
  default_meeting_goals: string[];
  default_persona: Record<string, any>;
  
  // Marketplace specific
  is_public: boolean;
  is_marketplace: boolean;
  price_cents: number;
  marketplace_category: string;
  
  // Rich metadata
  marketplace_info: {
    short_description: string;
    long_description: string;
    tags: string[];
    use_cases: string[];
    industries: string[];
    complexity_level: 'beginner' | 'intermediate' | 'advanced';
    setup_instructions: string;
    preview_images: string[];
    demo_video_url?: string;
  };
}
```

### 4. Revenue Sharing Model

#### Pricing Structure
- **Free Templates**: No cost, creator gets exposure
- **Paid Templates**: $5 - $500 per template
- **Subscription Templates**: Monthly/yearly access to template collections
- **Enterprise Templates**: Custom pricing for enterprise features

#### Revenue Split
- **Platform Fee**: 20% to YourVideoAgent
- **Creator Share**: 80% to template creator organization
- **Payment Processing**: Stripe fees deducted from platform share

#### Payout System
```sql
CREATE TABLE creator_payouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    gross_revenue_cents INTEGER NOT NULL,
    platform_fee_cents INTEGER NOT NULL,
    net_payout_cents INTEGER NOT NULL,
    stripe_transfer_id VARCHAR(255),
    payout_date TIMESTAMP,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'failed')),
    created_at TIMESTAMP DEFAULT NOW()
);
```

### 5. Template Verification & Quality Control

#### Approval Process
1. **Automatic Checks**:
   - Valid JSON schema
   - No malicious prompts
   - Required fields present
   - Image/video validation

2. **Manual Review**:
   - Content appropriateness
   - Quality assessment
   - Duplicate detection
   - Category accuracy

3. **Community Moderation**:
   - User reporting system
   - Rating-based quality control
   - Verified purchaser reviews

#### Quality Metrics
```sql
CREATE TABLE template_quality_metrics (
    template_id UUID PRIMARY KEY REFERENCES bot_templates(id),
    success_rate DECIMAL(5,2), -- % of successful bot deployments
    avg_setup_time_minutes INTEGER,
    user_satisfaction_score DECIMAL(2,1),
    support_response_time_hours INTEGER,
    last_updated TIMESTAMP DEFAULT NOW()
);
```

## Implementation Phases

### Phase 1: Organization Templates (MVP)
**Timeline: 2-3 weeks**

- [ ] Database schema updates
- [ ] Organization template CRUD APIs
- [ ] Frontend template builder
- [ ] Template permission system
- [ ] Basic template sharing (public/private)

### Phase 2: Marketplace Foundation
**Timeline: 3-4 weeks**

- [ ] Marketplace database schema
- [ ] Template publishing workflow
- [ ] Marketplace browse/search UI
- [ ] Basic payment integration (Stripe)
- [ ] Template categories and tagging

### Phase 3: Enhanced Marketplace
**Timeline: 4-5 weeks**

- [ ] Advanced search and filtering
- [ ] Template reviews and ratings
- [ ] Creator analytics dashboard
- [ ] Revenue sharing implementation
- [ ] Template preview/demo system

### Phase 4: Enterprise Features
**Timeline: 3-4 weeks**

- [ ] Template collections/bundles
- [ ] Enterprise template licensing
- [ ] Advanced analytics
- [ ] White-label marketplace
- [ ] API marketplace integration

## Technical Considerations

### Security & Validation
- **Prompt Injection Protection**: Validate system prompts for malicious content
- **Sandboxed Testing**: Test templates in isolated environments
- **Content Moderation**: AI-powered content screening for inappropriate material
- **Intellectual Property**: DMCA compliance and template plagiarism detection

### Performance & Scalability
- **Template Caching**: Redis cache for popular templates
- **CDN Integration**: CloudFront for template images/videos
- **Database Optimization**: Proper indexing for marketplace search
- **Search Engine**: Elasticsearch for advanced template search

### Frontend Architecture
```
src/
├── components/
│   ├── marketplace/
│   │   ├── TemplateCard.tsx
│   │   ├── TemplateSearch.tsx
│   │   ├── TemplateDetails.tsx
│   │   ├── PurchaseModal.tsx
│   │   └── CreatorDashboard.tsx
│   └── templates/
│       ├── TemplateBuilder.tsx
│       ├── TemplateEditor.tsx
│       └── TemplatePublisher.tsx
├── pages/
│   ├── MarketplacePage.tsx
│   ├── TemplateCreatorPage.tsx
│   └── MyTemplatesPage.tsx
└── services/
    ├── marketplaceService.ts
    ├── templateService.ts
    └── paymentService.ts
```

## Business Model Impact

### Revenue Streams
1. **Transaction Fees**: 20% of template sales
2. **Premium Marketplace**: Enhanced listing features
3. **Enterprise Licensing**: Custom template licensing deals
4. **Consulting Services**: Custom template development

### Value Propositions
- **For Creators**: Monetize AI expertise, build following
- **For Buyers**: Access to proven, specialized templates
- **For Platform**: Increased user engagement, new revenue stream

### Marketing Strategy
- **Creator Incentives**: Featured listings for high-quality templates
- **Community Building**: Template creator forums and events
- **Content Marketing**: Case studies of successful template implementations
- **Partner Program**: Integration with AI/automation consultancies

## Success Metrics

### Key Performance Indicators
- **Template Adoption**: # of templates created per organization
- **Marketplace Activity**: Template views, purchases, ratings
- **Creator Retention**: % of creators publishing multiple templates
- **Revenue Growth**: Monthly recurring revenue from template sales
- **Quality Metrics**: Average template rating, success rate

### Monitoring & Analytics
```sql
-- Daily marketplace metrics
CREATE VIEW daily_marketplace_metrics AS
SELECT 
    DATE(created_at) as date,
    COUNT(*) as templates_published,
    SUM(price_cents) as total_value_cents,
    AVG(rating_average) as avg_rating
FROM bot_templates 
WHERE is_marketplace = true 
GROUP BY DATE(created_at);
```

## Future Extensions

### Advanced Features
- **AI-Generated Templates**: GPT-4 assisted template creation
- **Template Versioning**: Version control for template updates
- **A/B Testing**: Built-in template performance testing
- **Integration Marketplace**: Templates with third-party integrations
- **Template Analytics**: Real-time performance insights for deployed bots

### Partnership Opportunities
- **AI Consulting Firms**: White-label marketplace solutions
- **Industry Associations**: Vertical-specific template collections
- **Educational Institutions**: Academic template sharing programs
- **Enterprise Software**: Integration with existing business tools

## Conclusion

The bot marketplace represents a significant opportunity to:
1. **Democratize AI**: Make specialized AI accessible to all organizations
2. **Create Ecosystem**: Build a thriving community of AI creators
3. **Generate Revenue**: Sustainable business model through transaction fees
4. **Accelerate Innovation**: Rapid development of industry-specific solutions

This roadmap provides a structured approach to building a comprehensive marketplace while maintaining the simplicity and effectiveness of the current template system.

---

**Next Steps**: 
1. Validate market demand through user interviews
2. Create detailed technical specifications for Phase 1
3. Design mockups for template creation and marketplace interfaces
4. Establish partnerships with potential template creators
5. Define content moderation and quality assurance processes
