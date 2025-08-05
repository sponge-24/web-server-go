# Web Server

A simple RESTful web server built with Go that provides basic user management functionality.

## Features

- **Create User**: Add new users to the system
- **Get User**: Retrieve user information by ID
- **Delete User**: Remove users from the system
- **In-memory Storage**: Uses a thread-safe in-memory cache for data storage
- **JSON API**: All endpoints accept and return JSON data

## Getting Started

### Prerequisites

- Go 1.24.5 or later

### Installation

1. Clone or download this repository
2. Navigate to the project directory:
   ```bash
   cd web-server
   ```

### Running the Server

#### Option 1: Run with Go
```bash
go run main.go handlers.go
```

#### Option 2: Build and Run
```bash
go build -o web-server.exe
./web-server.exe
```

The server will start and listen on port `8080`. You should see the message:
```
Server listening to :8080
```

## API Endpoints

### Root Endpoint
- **GET** `/`
  - Returns a welcome message
  - Response: `"Hey this is a web server implemented in go !"`

### User Management

#### Create User
- **POST** `/users`
- **Request Body**:
  ```json
  {
    "name": "John Doe"
  }
  ```
- **Response**: `204 No Content` on success
- **Error**: `400 Bad Request` if name is empty or JSON is invalid

#### Get User
- **GET** `/users/{id}`
- **Parameters**: `id` (integer) - User ID
- **Response**: 
  ```json
  {
    "name": "John Doe"
  }
  ```
- **Error**: `404 Not Found` if user doesn't exist

#### Delete User
- **DELETE** `/users/{id}`
- **Parameters**: `id` (integer) - User ID
- **Response**: `204 No Content` on success
- **Error**: `400 Bad Request` if user doesn't exist

## Example Usage

### Using curl

#### Create a user:
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Smith"}'
```

#### Get a user:
```bash
curl http://localhost:8080/users/1
```

#### Delete a user:
```bash
curl -X DELETE http://localhost:8080/users/1
```

#### Test the root endpoint:
```bash
curl http://localhost:8080/
```


## Technical Details

- **Concurrency**: Uses `sync.RWMutex` for thread-safe operations on the user cache
- **Data Storage**: In-memory map storage (data is lost when server restarts)
- **HTTP Router**: Uses Go's built-in `http.ServeMux` with path patterns
- **Error Handling**: Proper HTTP status codes and error messages
- **Content Type**: Automatically sets appropriate JSON content headers


## License

This project is for educational purposes.
