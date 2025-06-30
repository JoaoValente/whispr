import { Component, OnInit, OnDestroy, ViewChild, ElementRef } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, Validators, FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { Subscription } from 'rxjs';
import { ApiService } from '../../services/api.service';
import { SocketService, Message, Room, User } from '../../services/socket.service';
import { EncryptionService, EncryptionAlgorithm } from '../../services/encryption.service';

@Component({
  selector: 'app-chat',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, FormsModule],
  templateUrl: './chat.component.html',
  styleUrl: './chat.component.css'
})
export class ChatComponent implements OnInit, OnDestroy {
  @ViewChild('messagesContainer') messagesContainer!: ElementRef;
  @ViewChild('messageInput') messageInput!: ElementRef;

  currentUser: User | null = null;
  rooms: Room[] = [];
  messages: Message[] = [];
  onlineUsers: User[] = [];
  typingUsers: string[] = [];
  selectedRoom: Room | null = null;
  
  showCreateRoom = false;
  encryptionEnabled = true;
  selectedAlgorithm: EncryptionAlgorithm = 'AES256';
  availableAlgorithms: EncryptionAlgorithm[] = [];
  
  messageForm: FormGroup;
  createRoomForm: FormGroup;
  
  private subscriptions: Subscription[] = [];
  private typingTimer: any;

  constructor(
    private fb: FormBuilder,
    private apiService: ApiService,
    private socketService: SocketService,
    private encryptionService: EncryptionService,
    private router: Router
  ) {
    this.messageForm = this.fb.group({
      content: ['', [Validators.required, Validators.minLength(1)]]
    });

    this.createRoomForm = this.fb.group({
      name: ['', [Validators.required]],
      description: ['']
    });

    this.availableAlgorithms = this.encryptionService.getAvailableAlgorithms();
  }

  ngOnInit() {
    this.currentUser = this.apiService.getCurrentUser();
    
    // if (!this.currentUser) {
    //   this.router.navigate(['/login']);
    //   return;
    // }

    this.loadRooms();
    this.setupSocketSubscriptions();
  }

  ngOnDestroy() {
    this.subscriptions.forEach(sub => sub.unsubscribe());
    this.socketService.disconnect();
  }

  private setupSocketSubscriptions() {
    this.subscriptions.push(
      this.socketService.messages$.subscribe(messages => {
        this.messages = messages;
        setTimeout(() => this.scrollToBottom(), 100);
      }),
      
      this.socketService.users$.subscribe(users => {
        this.onlineUsers = users;
      }),
      
      this.socketService.typing$.subscribe(typing => {
        this.typingUsers = typing.filter(username => username !== this.currentUser?.username);
      })
    );
  }

  loadRooms() {
    this.apiService.getRooms().subscribe({
      next: (rooms) => {
        this.rooms = rooms;
        if (rooms.length > 0 && !this.selectedRoom) {
          this.selectRoom(rooms[0]);
        }
      },
      error: (error) => {
        console.error('Failed to load rooms:', error);
      }
    });
  }

  selectRoom(room: Room) {
    if (this.selectedRoom) {
      this.socketService.leaveRoom(this.selectedRoom.id);
    }
    
    this.selectedRoom = room;
    this.socketService.clearMessages();
    this.socketService.joinRoom(room.id);
    
    // Load existing messages
    this.apiService.getMessages(room.id).subscribe({
      next: (messages) => {
        this.messages = messages;
        setTimeout(() => this.scrollToBottom(), 100);
      },
      error: (error) => {
        console.error('Failed to load messages:', error);
      }
    });
  }

  createRoom() {
    if (this.createRoomForm.valid) {
      const { name, description } = this.createRoomForm.value;
      
      this.apiService.createRoom(name, description).subscribe({
        next: (room) => {
          this.rooms.push(room);
          this.showCreateRoom = false;
          this.createRoomForm.reset();
          this.selectRoom(room);
        },
        error: (error) => {
          console.error('Failed to create room:', error);
        }
      });
    }
  }

  async sendMessage() {
    if (this.messageForm.valid && this.selectedRoom && this.currentUser) {
      let content = this.messageForm.get('content')?.value.trim();
      
      if (this.encryptionEnabled) {
        try {
          content = await this.encryptionService.encryptMessage(content, this.selectedAlgorithm);
        } catch (error) {
          console.error('Encryption failed:', error);
        }
      }

      const message: Partial<Message> = {
        room_id: this.selectedRoom.id,
        user_id: this.currentUser.id,
        username: this.currentUser.username,
        content: content,
        algorithm: this.encryptionEnabled ? this.selectedAlgorithm : undefined,
        message_type: 'text'
      };

      this.socketService.sendMessage(message);
      this.messageForm.reset();
      this.messageInput.nativeElement.focus();
    }
  }

  handleKeyDown(event: KeyboardEvent) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.sendMessage();
    }
  }

  handleTyping() {
    if (this.selectedRoom) {
      this.socketService.startTyping(this.selectedRoom.id);
      
      clearTimeout(this.typingTimer);
      this.typingTimer = setTimeout(() => {
        if (this.selectedRoom) {
          this.socketService.stopTyping(this.selectedRoom.id);
        }
      }, 2000);
    }
  }

  toggleEncryption() {
    this.encryptionEnabled = !this.encryptionEnabled;
  }

  getTypingText(): string {
    if (this.typingUsers.length === 0) return '';
    if (this.typingUsers.length === 1) return `${this.typingUsers[0]} is typing...`;
    if (this.typingUsers.length === 2) return `${this.typingUsers.join(' and ')} are typing...`;
    return `${this.typingUsers.slice(0, -1).join(', ')} and ${this.typingUsers[this.typingUsers.length - 1]} are typing...`;
  }

  formatTime(timestamp: string | Date): string {
    const date = timestamp instanceof Date ? timestamp : new Date(timestamp); return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  }

  scrollToBottom() {
    if (this.messagesContainer) {
      const container = this.messagesContainer.nativeElement;
      container.scrollTop = container.scrollHeight;
    }
  }

  logout() {
    this.apiService.logout();
    this.socketService.disconnect();
    this.router.navigate(['/login']);
  }
}
