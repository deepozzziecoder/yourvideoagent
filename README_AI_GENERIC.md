# Generic AI Video Call Analysis Service

The AI service has been refactored to be completely generic and can analyze any type of video call, not just interviews. Users can now configure the AI to analyze different types of calls with custom goals, criteria, and prompts.

## Key Features

### 🎯 Configurable Analysis Goals
- **Communication Assessment**: Analyze clarity, tone, and effectiveness
- **Content Quality**: Evaluate relevance, depth, and accuracy
- **Behavioral Analysis**: Assess emotional state and behavioral patterns
- **Interaction Dynamics**: Monitor participant engagement and collaboration
- **Custom Categories**: Define your own analysis categories

### 🔧 Flexible Configuration
- **Call Types**: Interview, sales, meeting, support, training, therapy, medical, etc.
- **Participant Roles**: Define roles for each speaker in the call
- **Key Criteria**: Set specific evaluation criteria
- **Custom Prompts**: Add specialized analysis instructions

## Usage Examples

### 1. Job Interview Analysis
```go
config := services.VideoCallContext{
    CallType: "interview",
    AnalysisGoals: []string{
        "communication_assessment",
        "technical_competency", 
        "cultural_fit",
        "behavioral_indicators",
    },
    ParticipantRoles: map[string]string{
        "interviewer": "interviewer",
        "candidate": "candidate",
    },
    KeyCriteria: []string{
        "technical knowledge demonstration",
        "problem-solving approach",
        "communication clarity",
        "cultural alignment",
    },
}
```

### 2. Sales Call Analysis
```go
config := services.VideoCallContext{
    CallType: "sales_call",
    AnalysisGoals: []string{
        "rapport_building",
        "objection_handling",
        "product_knowledge",
        "closing_techniques",
    },
    ParticipantRoles: map[string]string{
        "sales_rep": "sales representative",
        "client": "potential customer",
    },
    KeyCriteria: []string{
        "relationship building",
        "needs identification", 
        "value proposition clarity",
        "closing effectiveness",
    },
}
```

### 3. Team Meeting Analysis
```go
config := services.VideoCallContext{
    CallType: "team_meeting",
    AnalysisGoals: []string{
        "collaboration_effectiveness",
        "decision_making_process",
        "participation_levels",
        "action_item_clarity",
    },
    ParticipantRoles: map[string]string{
        "manager": "team lead",
        "developer": "team member",
        "designer": "team member",
    },
    KeyCriteria: []string{
        "equal participation",
        "clear decision making",
        "actionable outcomes",
        "time management",
    },
}
```

### 4. Customer Support Analysis
```go
config := services.VideoCallContext{
    CallType: "customer_support",
    AnalysisGoals: []string{
        "problem_resolution",
        "customer_satisfaction",
        "empathy_demonstration",
        "technical_accuracy",
    },
    ParticipantRoles: map[string]string{
        "agent": "support representative",
        "customer": "customer seeking help",
    },
    KeyCriteria: []string{
        "issue understanding",
        "solution effectiveness",
        "empathetic communication",
        "customer satisfaction",
    },
}
```

## API Configuration

### Configure Session Analysis
```bash
POST /api/ai/configure/{sessionId}
Content-Type: application/json

{
  "call_type": "sales_call",
  "analysis_goals": [
    "rapport_building",
    "objection_handling",
    "closing_techniques"
  ],
  "participant_roles": {
    "sales_rep": "sales representative",
    "client": "potential customer"
  },
  "key_criteria": [
    "relationship building",
    "needs identification",
    "closing effectiveness"
  ],
  "context": "Enterprise software demo and sales discussion",
  "custom_prompts": {
    "analysis": "Focus on relationship building and technical objection handling"
  }
}
```

### Get Preset Configurations
```bash
GET /api/ai/presets
```

### Update Analysis Goals
```bash
PUT /api/ai/{sessionId}/goals
Content-Type: application/json

{
  "goals": [
    "communication_quality",
    "engagement_levels",
    "decision_making"
  ]
}
```

### Set Participant Roles
```bash
PUT /api/ai/{sessionId}/roles
Content-Type: application/json

{
  "roles": {
    "moderator": "meeting facilitator",
    "participant_1": "stakeholder",
    "participant_2": "subject matter expert"
  }
}
```

## Available Insight Types

- **`communication`** - Communication style, clarity, engagement
- **`content`** - Content quality, relevance, depth  
- **`behavioral`** - Behavioral patterns, emotional indicators
- **`interaction`** - Participant interactions, dynamics
- **`engagement`** - Attention, participation levels
- **`red_flag`** - Concerning patterns or issues
- **`opportunity`** - Areas for improvement or follow-up
- **`summary`** - Overall analysis and recommendations
- **`custom`** - User-defined analysis categories

## Confidence Levels

All insights include confidence scores (0.0 - 1.0):
- **0.9 - 1.0**: Very High Confidence
- **0.8 - 0.89**: High Confidence  
- **0.7 - 0.79**: Medium Confidence
- **0.6 - 0.69**: Low Confidence
- **< 0.6**: Very Low Confidence (filtered out)

## Severity Levels

Insights are categorized by severity:
- **`low`** - Minor observations or positive feedback
- **`medium`** - Notable patterns or areas for attention
- **`high`** - Significant concerns or strong recommendations
- **`critical`** - Urgent issues requiring immediate attention

## Custom Prompts

Add specialized analysis instructions for specific use cases:

```go
customPrompts := map[string]string{
    "analysis": "Focus on compliance with medical consultation best practices and patient communication guidelines.",
    "summary": "Provide specific recommendations for improving therapeutic rapport and treatment plan clarity.",
}
```

## Example Configurations

The service includes predefined configurations for common call types:

- **Interview** - Technical and behavioral assessment
- **Sales Call** - Rapport, objection handling, closing
- **Team Meeting** - Collaboration and decision making
- **Customer Support** - Problem resolution and satisfaction
- **Training Session** - Knowledge transfer and engagement
- **Therapy Session** - Therapeutic rapport and progress
- **Medical Consultation** - Clinical communication and care

## Real-time Analysis

The AI service provides real-time insights as the conversation progresses:

1. **Transcript Processing** - Analyzes final transcript segments
2. **Context Awareness** - Considers conversation history and participant roles
3. **Goal-Oriented Analysis** - Focuses on user-defined analysis goals
4. **WebSocket Broadcasting** - Delivers insights in real-time
5. **Confidence Filtering** - Only surfaces high-confidence insights

## Integration Notes

- The AI service automatically adapts its analysis based on the configured context
- Custom prompts allow for specialized analysis in specific domains
- Participant roles help the AI understand conversation dynamics
- Analysis goals focus the AI on what matters most to users
- The system maintains conversation context for more accurate insights

This generic approach makes the AI service suitable for any video call analysis use case while maintaining the sophisticated real-time analysis capabilities originally designed for interviews.
