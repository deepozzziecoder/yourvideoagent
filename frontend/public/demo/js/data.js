// Demo Data Configuration
window.DemoData = {
    // Interview mode data
    interview: {
        title: "Interview Session",
        participantName: "Sarah Johnson",
        participantEmail: "sarah.johnson@email.com",
        roleLabel: "Position",
        roleValue: "Senior Frontend Developer",
        transcripts: [
            { speaker: "Interviewer", text: "Hello Sarah, thanks for joining us today. Can you start by telling us a bit about yourself?", timestamp: 0 },
            { speaker: "Sarah", text: "Hi! Thank you for having me. I'm Sarah Johnson, and I've been working as a frontend developer for about 5 years now. I'm passionate about creating intuitive user experiences and have expertise in React, TypeScript, and modern CSS frameworks.", timestamp: 3000 },
            { speaker: "Interviewer", text: "That's great! What drew you to frontend development specifically?", timestamp: 8000 },
            { speaker: "Sarah", text: "I've always been interested in the intersection of technology and design. I love the immediate visual feedback you get from frontend work - you can see your code come to life instantly. Plus, knowing that your work directly impacts how users interact with a product is really motivating.", timestamp: 11000 },
            { speaker: "Interviewer", text: "Tell me about a challenging project you've worked on recently.", timestamp: 17000 },
            { speaker: "Sarah", text: "Recently, I led the redesign of our company's dashboard. The main challenge was improving performance while adding new features. We had to implement virtual scrolling for large datasets and optimize our React components. I also introduced TypeScript to catch errors early.", timestamp: 20000 },
            { speaker: "Interviewer", text: "How did you handle the TypeScript migration?", timestamp: 27000 },
            { speaker: "Sarah", text: "We did it gradually. I started by adding TypeScript to new components and then slowly migrated existing ones. I created type definitions for our API responses and shared utilities first. The key was getting buy-in from the team by showing how it caught bugs during development.", timestamp: 30000 },
            { speaker: "Interviewer", text: "What's your approach to testing frontend code?", timestamp: 37000 },
            { speaker: "Sarah", text: "I believe in a balanced testing strategy. Unit tests for utilities and hooks, integration tests for components using React Testing Library, and end-to-end tests for critical user flows with Cypress. I also use visual regression testing for design consistency.", timestamp: 40000 },
            { speaker: "Interviewer", text: "How do you stay updated with the rapidly changing frontend ecosystem?", timestamp: 47000 },
            { speaker: "Sarah", text: "I follow key developers on Twitter, read the React and Next.js blogs regularly, and attend local meetups when possible. I also allocate time each week to experiment with new tools in side projects. The key is being selective - not every new framework needs adoption.", timestamp: 50000 }
        ],
        insights: [
            {
                type: "communication",
                severity: "low",
                title: "Strong Communication Skills",
                description: "Candidate demonstrates clear and articulate communication, providing detailed explanations of technical concepts.",
                suggestions: ["Ask follow-up questions about specific technical implementations"],
                confidence: 0.92,
                timestamp: 5000
            },
            {
                type: "behavioral",
                severity: "low", 
                title: "Problem-Solving Approach",
                description: "Shows systematic thinking in approaching the TypeScript migration challenge.",
                suggestions: ["Explore more about their decision-making process", "Ask about handling team resistance to change"],
                confidence: 0.88,
                timestamp: 25000
            },
            {
                type: "coaching",
                severity: "medium",
                title: "Leadership Potential",
                description: "Demonstrates leadership qualities by leading the dashboard redesign and TypeScript migration.",
                suggestions: ["Probe deeper into leadership challenges", "Ask about team collaboration and conflict resolution"],
                confidence: 0.85,
                timestamp: 32000
            },
            {
                type: "communication",
                severity: "low",
                title: "Technical Depth",
                description: "Shows good understanding of testing strategies and frontend best practices.",
                suggestions: ["Challenge with more complex scenarios", "Ask about performance optimization strategies"],
                confidence: 0.90,
                timestamp: 42000
            },
            {
                type: "behavioral",
                severity: "low",
                title: "Continuous Learning",
                description: "Demonstrates commitment to staying current with technology trends and selective adoption of new tools.",
                suggestions: ["Ask about specific learning failures or challenges", "Explore how they evaluate new technologies"],
                confidence: 0.87,
                timestamp: 52000
            }
        ],
        filters: ['all', 'communication', 'behavioral', 'coaching', 'red_flag']
    },

    // Sales mode data
    sales: {
        title: "Sales Call",
        participantName: "Alex Chen",
        participantEmail: "alex.chen@techcorp.com",
        roleLabel: "Company",
        roleValue: "TechCorp Industries",
        transcripts: [
            { speaker: "Sales Rep", text: "Good afternoon Alex, thank you for taking the time to speak with me today. I understand you're looking for a solution to help with your team's productivity challenges?", timestamp: 0 },
            { speaker: "Alex", text: "Yes, that's right. We've been struggling with project management and communication across our engineering teams. We currently use a mix of tools but nothing feels integrated.", timestamp: 3000 },
            { speaker: "Sales Rep", text: "I see. Can you tell me more about the specific pain points you're experiencing? What's the biggest challenge your teams are facing right now?", timestamp: 8000 },
            { speaker: "Alex", text: "The main issue is visibility. Managers don't have real-time insight into project progress, and team members are constantly switching between different tools. It's creating a lot of overhead and missed deadlines.", timestamp: 11000 },
            { speaker: "Sales Rep", text: "That sounds frustrating. How is this impacting your business goals? Are you seeing delays in product releases or client deliverables?", timestamp: 17000 },
            { speaker: "Alex", text: "Absolutely. We've had to push back two major product launches this quarter, and our client satisfaction scores have dropped because we're not hitting our promised timelines. It's becoming a real competitive disadvantage.", timestamp: 20000 },
            { speaker: "Sales Rep", text: "I can understand how critical this is for your business. What's your current budget range for solving this problem? And who else would be involved in the decision-making process?", timestamp: 27000 },
            { speaker: "Alex", text: "We're looking at solutions in the $10-50K range annually. The decision would involve myself, our CTO, and our head of engineering. We need something that can scale with our team of about 50 developers.", timestamp: 30000 },
            { speaker: "Sales Rep", text: "That makes sense. Based on what you've shared, our platform could address all of these challenges. Would you be interested in seeing a demo next week? I could show you exactly how other companies your size have solved similar problems.", timestamp: 37000 },
            { speaker: "Alex", text: "Yes, I'd definitely be interested in a demo. What would be the implementation timeline if we decided to move forward?", timestamp: 40000 },
            { speaker: "Sales Rep", text: "Great! For a team your size, we typically see full implementation within 2-4 weeks. I'll send you a calendar invite for next Tuesday. In the meantime, I'll prepare some case studies from similar companies.", timestamp: 47000 },
            { speaker: "Alex", text: "Perfect. I'm looking forward to seeing how this could work for us. Thanks for your time today.", timestamp: 50000 }
        ],
        insights: [
            {
                type: "rapport",
                severity: "low",
                title: "Strong Rapport Building",
                description: "Sales rep effectively established rapport and showed genuine interest in understanding the prospect's challenges.",
                suggestions: ["Continue with consultative approach", "Reference specific pain points mentioned"],
                confidence: 0.91,
                timestamp: 5000
            },
            {
                type: "discovery",
                severity: "low", 
                title: "Effective Pain Point Discovery",
                description: "Successfully identified key business impact: delayed product launches and client satisfaction issues.",
                suggestions: ["Quantify the cost of delays", "Ask about competition impact"],
                confidence: 0.94,
                timestamp: 22000
            },
            {
                type: "qualification",
                severity: "low",
                title: "Budget & Decision Makers Qualified",
                description: "Prospect revealed budget range ($10-50K) and decision-making process including key stakeholders.",
                suggestions: ["Confirm timeline urgency", "Understand evaluation criteria"],
                confidence: 0.89,
                timestamp: 32000
            },
            {
                type: "closing",
                severity: "medium",
                title: "Good Next Step Commitment",
                description: "Successfully secured demo commitment and provided clear timeline expectations.",
                suggestions: ["Send calendar invite immediately", "Prepare relevant case studies", "Confirm stakeholder attendance"],
                confidence: 0.87,
                timestamp: 42000
            },
            {
                type: "opportunity",
                severity: "low",
                title: "High-Quality Opportunity",
                description: "Strong buying signals: budget qualified, pain identified, timeline discussed, multiple stakeholders involved.",
                suggestions: ["Prepare compelling demo", "Research prospect's competitors", "Plan implementation proposal"],
                confidence: 0.93,
                timestamp: 52000
            }
        ],
        filters: ['all', 'rapport', 'discovery', 'qualification', 'closing', 'opportunity']
    },

    // Support mode data
    support: {
        title: "Support Call",
        participantName: "Maria Rodriguez",
        participantEmail: "maria.rodriguez@customer.com",
        roleLabel: "Issue Type",
        roleValue: "Technical Support",
        transcripts: [
            { speaker: "Support Rep", text: "Hi Maria, thank you for calling. I see you're having trouble with your account login. Can you describe what's happening when you try to log in?", timestamp: 0 },
            { speaker: "Maria", text: "Hi, yes. Every time I try to log in, I enter my email and password, but it says 'invalid credentials' even though I know my password is correct. I've been using the same password for months.", timestamp: 3000 },
            { speaker: "Support Rep", text: "I understand how frustrating that must be. Let me look up your account. Can you confirm the email address you're using to log in?", timestamp: 8000 },
            { speaker: "Maria", text: "Sure, it's maria.rodriguez@customer.com. I tried resetting my password twice already, but I'm still getting the same error.", timestamp: 11000 },
            { speaker: "Support Rep", text: "I can see your account here, and I notice there were some recent security updates that might have affected your login. Let me check if your account got flagged for any reason.", timestamp: 17000 },
            { speaker: "Maria", text: "Oh, I did get an email about security updates last week, but I didn't think it would affect my existing login. Is that what's causing the problem?", timestamp: 20000 },
            { speaker: "Support Rep", text: "That's likely the issue. I can see your account was temporarily locked as a security precaution. I can unlock it right now and send you a secure reset link. Would that work for you?", timestamp: 27000 },
            { speaker: "Maria", text: "Yes, that would be great! How long will it take to get the reset link?", timestamp: 30000 },
            { speaker: "Support Rep", text: "I'm sending it to your email right now. You should receive it within the next few minutes. Once you click the link and set a new password, you'll be all set.", timestamp: 37000 },
            { speaker: "Maria", text: "Perfect! And this won't happen again with future security updates, right?", timestamp: 40000 },
            { speaker: "Support Rep", text: "We'll make sure to send clearer notifications about any actions needed during security updates. I'm also adding a note to your account about today's issue. Is there anything else I can help you with?", timestamp: 47000 },
            { speaker: "Maria", text: "No, that covers everything. Thank you so much for your help! You've been very patient and helpful.", timestamp: 50000 }
        ],
        insights: [
            {
                timestamp: 5000,
                type: 'categorization',
                title: 'Issue Category Identified',
                description: 'Authentication/Login issue detected',
                severity: 'medium',
                confidence: 0.92,
                suggestions: ['Check for recent security updates', 'Verify account status', 'Review login attempt logs']
            },
            {
                timestamp: 22000,
                type: 'resolution',
                title: 'Root Cause Found',
                description: 'Security update caused account lock',
                severity: 'low',
                confidence: 0.88,
                suggestions: ['Unlock account immediately', 'Send secure reset link', 'Document resolution steps']
            },
            {
                timestamp: 35000,
                type: 'satisfaction',
                title: 'High Customer Satisfaction',
                description: 'Positive sentiment detected - customer appreciates clear communication',
                severity: 'low',
                confidence: 0.95,
                suggestions: ['Continue clear explanations', 'Proactive communication about prevention', 'Document positive interaction']
            },
            {
                timestamp: 45000,
                type: 'escalation',
                title: 'Prevention Opportunity',
                description: 'Customer feedback suggests improving security update communications',
                severity: 'low',
                confidence: 0.78,
                suggestions: ['Update security notification templates', 'Add clearer action items to emails', 'Consider proactive customer outreach']
            }
        ],
        filters: ['all', 'categorization', 'resolution', 'satisfaction', 'escalation']
    },

    // Meeting mode data
    meeting: {
        title: "Team Planning Meeting",
        participantName: "Development Team",
        participantEmail: "dev-team@company.com",
        roleLabel: "Meeting Type",
        roleValue: "Sprint Planning",
        transcripts: [
            { speaker: "Product Manager", text: "Good morning everyone! Let's start our sprint planning for the next two weeks. We have several features to prioritize and I'd like to get everyone's input on capacity and timeline.", timestamp: 0 },
            { speaker: "Lead Developer", text: "Morning! I reviewed the backlog yesterday. The user authentication feature looks like our biggest item. My estimate is about 5-6 days for the full implementation including testing.", timestamp: 3000 },
            { speaker: "Designer", text: "I have the mockups ready for the authentication flow. There are a few edge cases we should discuss, especially around password reset and multi-factor authentication.", timestamp: 8000 },
            { speaker: "QA Engineer", text: "For the testing timeline, I'll need at least 2 days after development is complete. We should also plan for cross-browser testing and security testing.", timestamp: 11000 },
            { speaker: "Product Manager", text: "That sounds reasonable. What about the dashboard improvements? Are those dependencies we need to consider?", timestamp: 17000 },
            { speaker: "Frontend Developer", text: "The dashboard work is mostly independent, but we should coordinate on the user session management. I can start on the UI components while the backend work is happening.", timestamp: 20000 },
            { speaker: "Lead Developer", text: "Good point. Let's make sure we align on the API contracts early. I can have those ready by Wednesday so frontend can start integration.", timestamp: 27000 },
            { speaker: "Product Manager", text: "Excellent. So our action items are: API contracts by Wednesday, frontend starts UI work in parallel, and QA gets involved for testing planning. Any blockers or concerns?", timestamp: 30000 },
            { speaker: "Designer", text: "I need approval on the final designs by tomorrow to stay on schedule. Can we review them right after this meeting?", timestamp: 37000 },
            { speaker: "Product Manager", text: "Absolutely. Let's schedule 30 minutes right after this. Anything else?", timestamp: 40000 },
            { speaker: "QA Engineer", text: "Just want to confirm we have the test environment ready. IT mentioned some infrastructure changes last week.", timestamp: 47000 },
            { speaker: "Lead Developer", text: "I'll check with IT today and make sure everything is set up. If there are issues, I'll escalate immediately.", timestamp: 50000 }
        ],
        insights: [
            {
                timestamp: 5000,
                type: 'action_items',
                title: 'Action Item Identified',
                description: 'API contracts needed by Wednesday',
                severity: 'medium',
                confidence: 0.91,
                suggestions: ['Assign to Lead Developer', 'Set calendar reminder', 'Share with frontend team']
            },
            {
                timestamp: 22000,
                type: 'decision',
                title: 'Decision Point Captured',
                description: 'Parallel development approach approved',
                severity: 'low',
                confidence: 0.87,
                suggestions: ['Document decision rationale', 'Update project timeline', 'Communicate to stakeholders']
            },
            {
                timestamp: 32000,
                type: 'participation',
                title: 'Balanced Participation',
                description: 'All team members actively contributing to discussion',
                severity: 'low',
                confidence: 0.94,
                suggestions: ['Continue encouraging input', 'Maintain inclusive discussion style', 'Document all perspectives']
            },
            {
                timestamp: 42000,
                type: 'effectiveness',
                title: 'High Meeting Effectiveness',
                description: 'Clear action items, timeline, and next steps established',
                severity: 'low',
                confidence: 0.89,
                suggestions: ['Send summary email', 'Schedule follow-up reviews', 'Track action item progress']
            }
        ],
        filters: ['all', 'action_items', 'decision', 'participation', 'effectiveness']
    }
};
