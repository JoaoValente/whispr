import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { BehaviorSubject, Observable, tap } from 'rxjs';
import { User, AuthResponse, Room, Message } from './socket.service';

@Injectable({
  providedIn: 'root'
})
export class ApiService {
  private readonly baseUrl = 'http://localhost:8080/api/v1';
  private currentUserSubject = new BehaviorSubject<User | null>(null);
  private tokenSubject = new BehaviorSubject<string | null>(null);

  public currentUser$ = this.currentUserSubject.asObservable();
  public token$ = this.tokenSubject.asObservable();

  constructor(private http: HttpClient) {
    // Load token from localStorage on service initialization
    const token = localStorage.getItem('chat_token');
    if (token) {
      this.tokenSubject.next(token);
    }

    const userData = localStorage.getItem('chat_user');
    if (userData) {
      this.currentUserSubject.next(JSON.parse(userData));
    }
  }

  private getHeaders(): HttpHeaders {
    const token = this.tokenSubject.value;
    return new HttpHeaders({
      'Content-Type': 'application/json',
      ...(token && { 'Authorization': `Bearer ${token}` })
    });
  }

  login(username: string, password: string): Observable<AuthResponse> {
    return this.http.post<AuthResponse>(`${this.baseUrl}/auth/login`, {
      username,
      password
    }).pipe(
      tap(response => {
        this.setAuthData(response);
      })
    );
  }

  register(username: string, email: string, password: string): Observable<AuthResponse> {
    return this.http.post<AuthResponse>(`${this.baseUrl}/auth/register`, {
      username,
      email,
      password
    }).pipe(
      tap(response => {
        this.setAuthData(response);
      })
    );
  }

  private setAuthData(authResponse: AuthResponse): void {
    localStorage.setItem('chat_token', authResponse.token);
    localStorage.setItem('chat_user', JSON.stringify(authResponse.user));
    this.tokenSubject.next(authResponse.token);
    this.currentUserSubject.next(authResponse.user);
  }

  logout(): void {
    localStorage.removeItem('chat_token');
    localStorage.removeItem('chat_user');
    this.tokenSubject.next(null);
    this.currentUserSubject.next(null);
  }

  getRooms(): Observable<Room[]> {
    return this.http.get<Room[]>(`${this.baseUrl}/rooms`, {
      headers: this.getHeaders()
    });
  }

  createRoom(name: string, description: string, isPrivate: boolean = false): Observable<Room> {
    return this.http.post<Room>(`${this.baseUrl}/rooms`, {
      name,
      description,
      is_private: isPrivate
    }, {
      headers: this.getHeaders()
    });
  }

  getMessages(roomId: string): Observable<Message[]> {
    return this.http.get<Message[]>(`${this.baseUrl}/rooms/${roomId}/messages`, {
      headers: this.getHeaders()
    });
  }

  isAuthenticated(): boolean {
    return !!this.tokenSubject.value;
  }

  getCurrentUser(): User | null {
    return this.currentUserSubject.value;
  }
}
