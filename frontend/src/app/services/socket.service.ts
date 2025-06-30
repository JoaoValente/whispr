import { Injectable } from '@angular/core';
import { BehaviorSubject, Observable } from 'rxjs';

export interface Message {
  id?: string;
  type: string;
  username: string;
  content: string;
  timestamp: Date | string;
  roomId?: string;
  room_id?: string;
  user_id?: string;
  encrypted?: boolean;
  algorithm?: string;
  message_type?: string;
}

export interface User {
  id: string;
  username: string;
  email?: string;
  createdAt?: Date;
  isOnline?: boolean;
}

export interface Room {
  id: string;
  name: string;
  description?: string;
  createdAt: Date;
  createdBy: string;
  userCount?: number;
  isPrivate?: boolean;
  is_private?: boolean;
  encryptionEnabled?: boolean;
}

export interface AuthResponse {
  token: string;
  user: User;
  message?: string;
}

@Injectable({
  providedIn: 'root'
})
export class SocketService {
  private ws: WebSocket | null = null;
  private url = 'ws://localhost:8080/ws';
  
  private messagesSubject = new BehaviorSubject<Message[]>([]);
  private usersSubject = new BehaviorSubject<User[]>([]);
  private typingSubject = new BehaviorSubject<string[]>([]);
  private isConnectedSubject = new BehaviorSubject<boolean>(false);
  private connectionErrorSubject = new BehaviorSubject<string | null>(null);

  public messages$ = this.messagesSubject.asObservable();
  public users$ = this.usersSubject.asObservable();
  public typing$ = this.typingSubject.asObservable();
  public isConnected$ = this.isConnectedSubject.asObservable();
  public connectionError$ = this.connectionErrorSubject.asObservable();

  constructor() {}

  connect(): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      return;
    }

    try {
      this.ws = new WebSocket(this.url);

      this.ws.onopen = () => {
        console.log('WebSocket connected');
        this.isConnectedSubject.next(true);
        this.connectionErrorSubject.next(null);
      };

      this.ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          
          switch (data.type) {
            case 'message':
              const message: Message = data;
              const currentMessages = this.messagesSubject.value;
              this.messagesSubject.next([...currentMessages, message]);
              break;
              
            case 'users':
              this.usersSubject.next(data.users || []);
              break;
              
            case 'typing':
              this.typingSubject.next(data.users || []);
              break;
              
            case 'user_joined':
            case 'user_left':
              if (data.user) {
                const currentUsers = this.usersSubject.value;
                if (data.type === 'user_joined') {
                  this.usersSubject.next([...currentUsers, data.user]);
                } else {
                  this.usersSubject.next(currentUsers.filter(u => u.id !== data.user.id));
                }
              }
              break;
              
            default:
              console.log('Unknown message type:', data.type);
          }
        } catch (error) {
          console.error('Error parsing message:', error);
        }
      };

      this.ws.onclose = (event) => {
        console.log('WebSocket closed:', event.code, event.reason);
        this.isConnectedSubject.next(false);
        
        setTimeout(() => {
          if (!this.isConnectedSubject.value) {
            this.connect();
          }
        }, 3000);
      };

      this.ws.onerror = (error) => {
        console.error('WebSocket error:', error);
        this.connectionErrorSubject.next('Connection failed');
        this.isConnectedSubject.next(false);
      };

    } catch (error) {
      console.error('Failed to create WebSocket connection:', error);
      this.connectionErrorSubject.next('Failed to create connection');
    }
  }

  disconnect(): void {
    if (this.ws) {
      this.ws.close();
      this.ws = null;
      this.isConnectedSubject.next(false);
    }
  }

  sendMessage(messageOrUsername: string | Partial<Message>, content?: string, roomId?: string): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      let message: any;
      
      if (typeof messageOrUsername === 'string') {
        message = {
          type: 'message',
          username: messageOrUsername,
          content: content!,
          timestamp: new Date(),
          roomId
        };
      } else {
        const msg = messageOrUsername;
        message = {
          type: 'message',
          username: msg.username!,
          content: msg.content!,
          timestamp: new Date(),
          roomId: msg.room_id || msg.roomId,
          user_id: msg.user_id,
          encrypted: msg.encrypted,
          algorithm: msg.algorithm,
          message_type: msg.message_type
        };
      }
      
      this.ws.send(JSON.stringify(message));
    } else {
      console.error('WebSocket is not connected');
      this.connectionErrorSubject.next('Cannot send message: not connected');
    }
  }

  joinRoom(username: string, roomId?: string): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const joinMessage = {
        type: 'join',
        username,
        roomId,
        timestamp: new Date()
      };
      
      this.ws.send(JSON.stringify(joinMessage));
    }
  }

  leaveRoom(username: string, roomId?: string): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const leaveMessage = {
        type: 'leave',
        username,
        roomId,
        timestamp: new Date()
      };
      
      this.ws.send(JSON.stringify(leaveMessage));
    }
  }

  startTyping(username: string, roomId?: string): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const typingMessage = {
        type: 'typing_start',
        username,
        roomId,
        timestamp: new Date()
      };
      
      this.ws.send(JSON.stringify(typingMessage));
    }
  }

  stopTyping(username: string, roomId?: string): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const typingMessage = {
        type: 'typing_stop',
        username,
        roomId,
        timestamp: new Date()
      };
      
      this.ws.send(JSON.stringify(typingMessage));
    }
  }

  clearMessages(): void {
    this.messagesSubject.next([]);
  }

  getConnectionState(): number {
    return this.ws ? this.ws.readyState : WebSocket.CLOSED;
  }
}
