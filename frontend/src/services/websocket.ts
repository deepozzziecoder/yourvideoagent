export interface WebSocketMessage {
  type: string;
  session_id: string;
  data: any;
  timestamp: string;
}

export interface TranscriptData {
  id?: string;
  transcript_id?: string;
  session_id: string;
  speaker: string;
  speaker_id?: number;
  text: string;
  content?: string; // Backend field name
  is_final: boolean;
  is_partial?: boolean; // Backend field name
  confidence: number;
  timestamp: string;
  start_time?: number;
  end_time?: number;
  sequence_number?: number;
}

export interface AIInsightData {
  id: string;
  session_id: string;
  type: string;
  category: string;
  title: string;
  description: string;
  confidence: number;
  severity: string;
  timestamp: string;
  suggestions?: string[];
}

export type WebSocketEventHandler = (data: any) => void;

export class WebSocketService {
  private ws: WebSocket | null = null;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 1000;
  private handlers = new Map<string, WebSocketEventHandler[]>();
  private isConnecting = false;
  private sessionId: string;
  private token?: string;
  private recentMessages = new Map<string, number>(); // For deduplication
  private readonly messageTTL = 5000; // 5 seconds

  constructor(
    sessionId: string,
    token?: string
  ) {
    this.sessionId = sessionId;
    this.token = token;
  }

  connect(): Promise<void> {
    if (this.isConnecting || (this.ws && this.ws.readyState === WebSocket.OPEN)) {
      return Promise.resolve();
    }

    this.isConnecting = true;
    
    return new Promise((resolve, reject) => {
      try {
        const wsUrl = this.buildWebSocketUrl();
        console.log('[WebSocket] Connecting to:', wsUrl);
        
        this.ws = new WebSocket(wsUrl);
        
        this.ws.onopen = () => {
          console.log('[WebSocket] Connected successfully');
          this.isConnecting = false;
          this.reconnectAttempts = 0;
          this.emit('connection_established', { connected: true });
          resolve();
        };
        
        this.ws.onmessage = (event) => {
          try {
            const message: WebSocketMessage = JSON.parse(event.data);
            
            // Generate a unique key for this message to detect duplicates
            const messageKey = this.generateMessageKey(message);
            const now = Date.now();
            
            // Check if we've seen this message recently
            if (this.recentMessages.has(messageKey)) {
              const lastSeen = this.recentMessages.get(messageKey)!;
              if (now - lastSeen < this.messageTTL) {
                console.log('[WebSocket] Ignoring duplicate message:', messageKey);
                return;
              }
            }
            
            // Store this message timestamp
            this.recentMessages.set(messageKey, now);
            
            // Clean up old entries periodically
            this.cleanupOldMessages(now);
            
            console.log('[WebSocket] Received message:', {
              type: message.type,
              session_id: message.session_id,
              data: message.data,
              messageKey
            });
            
            // Transform transcript data to match expected interface
            if (message.type === 'transcript_partial' || message.type === 'transcript_final') {
              const transformedData = this.transformTranscriptData(message.data);
              console.log('[WebSocket] Transformed transcript data:', transformedData);
              this.emit(message.type, transformedData);
            } else {
              this.emit(message.type, message.data);
            }
          } catch (error) {
            console.error('[WebSocket] Failed to parse message:', error);
          }
        };
        
        this.ws.onclose = (event) => {
          console.log('[WebSocket] Disconnected:', event.code, event.reason);
          this.isConnecting = false;
          this.emit('connection_closed', { code: event.code, reason: event.reason });
          
          if (!event.wasClean && this.reconnectAttempts < this.maxReconnectAttempts) {
            this.scheduleReconnect();
          }
        };
        
        this.ws.onerror = (error) => {
          console.error('[WebSocket] Error:', error);
          this.isConnecting = false;
          this.emit('connection_error', { error });
          reject(error);
        };
        
      } catch (error) {
        this.isConnecting = false;
        reject(error);
      }
    });
  }

  disconnect(): void {
    if (this.ws) {
      this.ws.close(1000, 'Manual disconnect');
      this.ws = null;
    }
  }

  private buildWebSocketUrl(): string {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = import.meta.env.VITE_API_URL || 'localhost:8080';
    const baseHost = host.replace(/^https?:\/\//, '').replace(/\/api$/, '');
    let url = `${protocol}//${baseHost}/ws/interview/${this.sessionId}`;
    
    if (this.token) {
      url += `?token=${this.token}`;
    }
    
    return url;
  }

  private scheduleReconnect(): void {
    this.reconnectAttempts++;
    const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1);
    
    console.log(`[WebSocket] Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`);
    
    setTimeout(() => {
      this.connect().catch(error => {
        console.error('[WebSocket] Reconnection failed:', error);
      });
    }, delay);
  }

  send(type: string, data: any): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const message = {
        action: type,
        data,
        timestamp: new Date().toISOString()
      };
      this.ws.send(JSON.stringify(message));
    } else {
      console.warn('[WebSocket] Cannot send message - not connected');
    }
  }

  on(eventType: string, handler: WebSocketEventHandler): void {
    if (!this.handlers.has(eventType)) {
      this.handlers.set(eventType, []);
    }
    this.handlers.get(eventType)!.push(handler);
  }

  off(eventType: string, handler: WebSocketEventHandler): void {
    const handlers = this.handlers.get(eventType);
    if (handlers) {
      const index = handlers.indexOf(handler);
      if (index !== -1) {
        handlers.splice(index, 1);
      }
    }
  }

  private emit(eventType: string, data: any): void {
    const handlers = this.handlers.get(eventType);
    if (handlers) {
      handlers.forEach(handler => {
        try {
          handler(data);
        } catch (error) {
          console.error('[WebSocket] Handler error:', error);
        }
      });
    }
  }

  private generateMessageKey(message: WebSocketMessage): string {
    // Create a unique key for transcript messages to detect duplicates
    if (message.type === 'transcript_partial' || message.type === 'transcript_final') {
      const data = message.data;
      const content = (data.content || data.text || '').substring(0, 50); // First 50 chars
      const speaker = data.speaker || '';
      const isFinal = data.is_partial === false || data.is_final === true;
      return `${message.type}:${speaker}:${isFinal}:${content}`;
    }
    
    // For other message types, use a simpler key
    return `${message.type}:${message.session_id}:${JSON.stringify(message.data).substring(0, 100)}`;
  }

  private cleanupOldMessages(now: number): void {
    // Remove messages older than TTL to prevent memory leaks
    for (const [key, timestamp] of this.recentMessages.entries()) {
      if (now - timestamp > this.messageTTL) {
        this.recentMessages.delete(key);
      }
    }
  }

  private transformTranscriptData(data: any): TranscriptData {
    // Handle both backend RealTimeTranscriptUpdate and frontend TranscriptData formats
    return {
      id: data.transcript_id || data.id || `temp_${Date.now()}_${Math.random()}`,
      transcript_id: data.transcript_id,
      session_id: data.session_id || this.sessionId,
      speaker: data.speaker || 'Unknown Speaker',
      speaker_id: data.speaker_id || data.speakerID,
      text: data.content || data.text || '',
      content: data.content,
      is_final: data.is_partial === false || data.is_final === true,
      is_partial: data.is_partial,
      confidence: data.confidence || 0.9,
      timestamp: data.timestamp || new Date().toISOString(),
      start_time: data.start_time || data.startTime,
      end_time: data.end_time || data.endTime,
      sequence_number: data.sequence_number || data.sequenceNumber
    };
  }

  isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  getConnectionState(): string {
    if (!this.ws) return 'disconnected';
    
    switch (this.ws.readyState) {
      case WebSocket.CONNECTING: return 'connecting';
      case WebSocket.OPEN: return 'connected';
      case WebSocket.CLOSING: return 'closing';
      case WebSocket.CLOSED: return 'closed';
      default: return 'unknown';
    }
  }
}
