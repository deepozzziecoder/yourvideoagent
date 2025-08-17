# Recall.ai Integration Implementation Guide

This guide shows how to integrate the working Recall.ai implementation into your YourVideoAgent project.

## Overview

The implementation includes:
- **RecallService**: Core Recall.ai API client
- **RecallAIInterviewService**: Interview-specific service that integrates with your database
- **RecallAIHandler**: HTTP handlers for API endpoints
- **TranscriptAggregationService**: For processing transcript events
- **Webhook handling**: For real-time transcript and bot status updates

## Files Created/Updated

### Core Services
- `backend/internal/services/recall_service.go` - Updated with working implementation
- `backend/internal/services/recall_ai_interview_service.go` - New service for interview integration
- `backend/internal/services/transcript_aggregation_service.go` - New aggregation service

### Handlers
- `backend/internal/handlers/recall_ai_handler.go` - New HTTP handlers

## Environment Variables

Your existing `.env` file already includes Recall.ai configuration. Make sure these are set:

```bash
# Recall.ai Configuration for Real-time Meeting Transcription
RECALL_AI_API_KEY=2aa9671e20a5d9d498a92a1720a483f52319b112
RECALL_AI_BASE_URL=https://us-west-2.recall.ai/api/v1
RECALL_AI_WEBHOOK_URL=https://cvseeyou.com/api/webhooks/recall/transcript
```

## Integration Steps

### 1. Update Your Main Server

In your main server file (e.g., `cmd/server/main.go`), add the Recall.ai services:

```go
package main

import (
    // ... existing imports
    "github.com/theeufj/yourvideoagent/internal/services"
    "github.com/theeufj/yourvideoagent/internal/handlers"
)

func main() {
    // ... existing setup code

    // Initialize Recall.ai services
    recallAIInterviewService := services.NewRecallAIInterviewService(cfg, db)
    transcriptAggregator := services.NewTranscriptAggregationService()
    
    // Initialize handlers
    recallAIHandler := handlers.NewRecallAIHandler(recallAIInterviewService, db)
    
    // Setup routes
    router := mux.NewRouter()
    handlers.SetupRecallAIRoutes(router, recallAIHandler)
    
    // ... rest of your server setup
}
```

### 2. Database Integration

The implementation works with your existing database schema. Key tables used:
- `interview_sessions` - For tracking bot status and session info
- `interview_transcripts` - For storing transcript data

### 3. API Endpoints

The implementation provides these endpoints:

```
GET  /api/interviews/recall/test              - Test Recall.ai connection
POST /api/interviews/recall/start             - Start transcription
POST /api/interviews/recall/{sessionID}/stop  - Stop transcription
GET  /api/interviews/recall/{sessionID}/status - Get transcription status
POST /api/webhooks/recall                     - Webhook endpoint
```

### 4. Starting a Transcription

Example API call to start transcription:

```bash
curl -X POST http://localhost:8080/api/interviews/recall/start \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "your-session-uuid",
    "meeting_url": "https://zoom.us/j/123456789",
    "provider": "assembly_ai_v3_streaming"
  }'
```

Response:
```json
{
  "success": true,
  "bot_id": "bot_12345",
  "session_id": "your-session-uuid",
  "status": "starting",
  "message": "Recall.ai bot created successfully and joining meeting"
}
```

### 5. Webhook Processing

The webhook endpoint at `/api/webhooks/recall` handles:
- Transcript data (real-time and final)
- Bot status changes
- Recording completion events

### 6. Advanced Features from Working Implementation

To get the full working implementation, you can also add these components from the provided examples:

#### Management Handler (Optional)
For advanced bot management features:
- Multiple transcription providers
- AI recommendations
- Session listing and debugging

#### Bot Lifecycle Webhook Handler (Optional)
For detailed bot status tracking:
- Bot joining/leaving events
- Recording permission handling
- Error state management

#### WebSocket Integration (Optional)
For real-time frontend updates:
- Live transcript streaming
- Bot status notifications
- Real-time insights

## Usage Examples

### Basic Workflow

1. **Create Interview Session** (via your existing API)
2. **Start Recall.ai Bot**:
   ```bash
   POST /api/interviews/recall/start
   {
     "session_id": "session-uuid",
     "meeting_url": "https://zoom.us/j/123456789"
   }
   ```
3. **Monitor Status**:
   ```bash
   GET /api/interviews/recall/session-uuid/status
   ```
4. **Stop Bot** (when interview ends):
   ```bash
   POST /api/interviews/recall/session-uuid/stop
   {
     "bot_id": "bot_12345"
   }
   ```

### Error Handling

The implementation includes comprehensive error handling:
- API connection failures
- Bot creation errors
- Webhook validation
- Database operation failures

### Logging

All operations are logged with the `[RecallAI]` prefix for easy filtering:
```
[RecallAI] Creating bot for meeting: https://zoom.us/j/123456789, session: session-uuid
[RecallAI] Bot created successfully: ID=bot_12345, Status=starting
[RecallAI] Webhook received: transcript.data for session: session-uuid
```

## Testing

### Test API Connection
```bash
curl http://localhost:8080/api/interviews/recall/test
```

Expected response:
```json
{
  "success": true,
  "message": "Recall.ai service is configured and ready",
  "provider": "recall_ai"
}
```

### Test Webhook Endpoint
```bash
curl -X POST http://localhost:8080/api/webhooks/recall \
  -H "Content-Type: application/json" \
  -d '{"event":"test","data":{"bot":{"id":"test","metadata":{}}}}'
```

## Troubleshooting

### Common Issues

1. **"CloudFront 403 error"**
   - Check API key validity
   - Verify base URL is correct
   - Check rate limits

2. **"Session not found"**
   - Ensure session exists in database
   - Verify session ID format (UUID)

3. **"Failed to create bot"**
   - Check meeting URL format
   - Verify meeting is accessible
   - Check Recall.ai service status

### Debug Mode

Enable debug logging by setting log level to debug in your application.

## Next Steps

1. **Deploy**: Update your production environment variables
2. **Monitor**: Set up monitoring for webhook endpoint
3. **Scale**: Consider rate limiting for API endpoints
4. **Enhance**: Add the advanced features from the working implementation

## Additional Components

The working implementation also includes these optional components that you can add:

- **RecallAIManagementHandler**: Advanced bot management
- **RecallBotWebhookHandler**: Detailed bot lifecycle tracking  
- **WebSocket integration**: Real-time frontend updates
- **AI analysis**: Transcript aggregation and insights

Refer to the provided working implementation files for these advanced features.
