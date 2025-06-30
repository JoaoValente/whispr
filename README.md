# RealTime Chat - Secure Encrypted Messaging

A modern, real-time chat application built with **Angular**, **Go**, **RabbitMQ**, **WebSockets**, and **Docker**. Features end-to-end encryption with multiple algorithms, sleek UI design using **Tailwind CSS** and **Bootstrap**, and a microservices architecture.

## 🚀 Features

- **Real-time messaging** with WebSocket connections
- **End-to-end encryption** with multiple algorithms (AES256, SHA256, MD5)
- **Microservices architecture** with Go backend services
- **Modern UI** with Tailwind CSS and Bootstrap
- **Message queuing** with RabbitMQ
- **Docker containerization** for easy deployment
- **Multiple chat rooms** support
- **User authentication** with JWT tokens
- **Typing indicators** and online status
- **Responsive design** for all devices

## 🏗️ Architecture

### Backend (Go Microservices)
- **Gateway Service** - Main API gateway with WebSocket support
- **Auth Service** - User authentication and authorization
- **Message Service** - Message handling and encryption/decryption
- **Room Service** - Chat room management
- **RabbitMQ** - Message broker for inter-service communication

### Frontend (Angular)
- **Modern UI** with Tailwind CSS and Bootstrap
- **Real-time updates** with Socket.io client
- **Encryption controls** for message security
- **Responsive design** for mobile and desktop

## 🛠️ Technologies Used

### Backend
- **Go 1.23+** - Backend programming language
- **Gin** - HTTP web framework
- **Gorilla WebSocket** - WebSocket implementation
- **RabbitMQ** - Message broker
- **JWT** - Authentication tokens
- **Docker** - Containerization

### Frontend
- **Angular 19** - Frontend framework
- **Tailwind CSS** - Utility-first CSS framework
- **Bootstrap 5** - UI components
- **Socket.io Client** - Real-time communication
- **RxJS** - Reactive programming
- **TypeScript** - Type-safe JavaScript

## 🚀 Quick Start

### Prerequisites
- Docker and Docker Compose
- Node.js 18+ (for local development)
- Go 1.23+ (for local development)

### Using Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd realTiimeChat
   ```

2. **Start all services**
   ```bash
   docker-compose up -d
   ```

3. **Access the application**
   - Frontend: http://localhost:4200
   - RabbitMQ Management: http://localhost:15672 (admin/admin123)
   - Gateway API: http://localhost:8080

### Local Development

#### Backend Setup
```bash
cd backend

# Download dependencies
go mod download

# Start RabbitMQ (using Docker)
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:3-management

# Start Gateway Service
go run cmd/gateway/main.go

# Start Auth Service (in another terminal)
go run cmd/auth-service/main.go

# Start Message Service (in another terminal)
go run cmd/message-service/main.go

# Start Room Service (in another terminal)
go run cmd/room-service/main.go
```

#### Frontend Setup
```bash
cd frontend

# Install dependencies
npm install

# Start development server
npm start
```

## 📱 Usage

### Getting Started
1. **Create an account** or **login** with existing credentials
2. **Join a chat room** or create a new one
3. **Start chatting** with real-time messages
4. **Enable encryption** and choose your preferred algorithm
5. **Invite others** to join your chat rooms

### Encryption Features
- **AES256** - Symmetric encryption for secure messaging
- **SHA256** - Cryptographic hash function
- **MD5** - Message digest algorithm
- **Toggle encryption** on/off per message
- **Visual indicators** show encryption status

### Room Management
- **Create public/private rooms**
- **Real-time user presence**
- **Join/leave notifications**
- **Typing indicators**

## 🔧 Configuration

### Environment Variables

#### Backend Services
```bash
# Gateway Service
PORT=8080
RABBITMQ_URL=amqp://admin:admin123@localhost:5672/
JWT_SECRET=your-super-secret-jwt-key
ENVIRONMENT=development

# Other Services
RABBITMQ_URL=amqp://admin:admin123@localhost:5672/
ENVIRONMENT=development
```

#### Frontend
```bash
# API endpoints are configured in services
API_BASE_URL=http://localhost:8080/api/v1
WEBSOCKET_URL=ws://localhost:8080
```

## 🐳 Docker Services

### Services Overview
- **rabbitmq** - Message broker (port 5672, management 15672)
- **gateway** - API gateway and WebSocket server (port 8080)
- **auth-service** - Authentication microservice
- **message-service** - Message processing and encryption
- **room-service** - Room management
- **frontend** - Angular application (port 4200)

### Docker Commands
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f [service-name]

# Stop all services
docker-compose down

# Rebuild services
docker-compose up --build

# Scale services
docker-compose up --scale message-service=3
```

## 🔒 Security Features

- **JWT Authentication** - Secure token-based authentication
- **Password Hashing** - bcrypt for secure password storage
- **Message Encryption** - Multiple encryption algorithms
- **CORS Protection** - Cross-origin request security
- **Input Validation** - Server and client-side validation
- **Secure Headers** - Security headers in nginx configuration

## 🎨 UI/UX Features

- **Glass morphism design** - Modern frosted glass effects
- **Gradient backgrounds** - Beautiful color gradients
- **Smooth animations** - CSS transitions and keyframes
- **Responsive layout** - Mobile-first design approach
- **Dark theme** - Easy on the eyes
- **Real-time indicators** - Typing, online status, encryption status
- **Bootstrap components** - Consistent UI elements
- **Custom scrollbars** - Styled scrollbars for better UX

## 🔄 Message Flow

1. **User sends message** through Angular frontend
2. **WebSocket connection** sends to Gateway service
3. **Gateway publishes** message to RabbitMQ
4. **Message service** processes and encrypts message
5. **Message stored** and broadcasted to room participants
6. **Real-time updates** sent to all connected clients

## 📊 Monitoring

### RabbitMQ Management
- Access: http://localhost:15672
- Username: admin
- Password: admin123
- Monitor message queues, exchanges, and connections

### Application Logs
```bash
# View all logs
docker-compose logs -f

# View specific service logs
docker-compose logs -f gateway
docker-compose logs -f message-service
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🔮 Future Enhancements

- **File sharing** - Upload and share files in chat
- **Voice messages** - Record and send audio messages
- **Video calling** - WebRTC integration for video calls
- **Message reactions** - Emoji reactions to messages
- **Message threading** - Reply to specific messages
- **Push notifications** - Browser push notifications
- **Database persistence** - PostgreSQL/MongoDB integration
- **Redis caching** - Improve performance with caching
- **Load balancing** - Nginx load balancer for scaling
- **OAuth integration** - Login with Google, GitHub, etc.

## 📞 Support

If you have any questions or need help, please:
1. Check the [documentation](docs/)
2. Search existing [issues](issues)
3. Create a new [issue](issues/new)

---

**Built with ❤️ using Go, Angular, RabbitMQ, and Docker**