# Bookstore Go API

A simple RESTful API for managing books built with Go, using Gorilla Mux for routing and GORM for database operations.

## Features

- **CRUD Operations**: Create, Read, Update, and Delete books
- **RESTful API**: Clean and intuitive API endpoints
- **MySQL Database**: Persistent data storage with GORM ORM
- **JSON Responses**: All endpoints return JSON formatted data
- **Auto Migration**: Database schema automatically created on startup

## Tech Stack

- **Go 1.24.6**: Backend programming language
- **Gorilla Mux**: HTTP router and URL matcher
- **GORM**: Go ORM library for database operations
- **MySQL**: Relational database for data persistence

## Project Structure

```
bookstore-go/
├── cmd/
│   └── main/
│       └── main.go                 # Application entry point
├── pkg/
│   ├── config/
│   │   └── app.go                  # Database configuration
│   ├── controllers/
│   │   └── book-controller.go      # HTTP request handlers
│   ├── models/
│   │   └── book.go                 # Book model and database methods
│   ├── routes/
│   │   └── bookstore-routes.go     # API route definitions
│   └── utils/
│       └── utils.go                # Utility functions
├── go.mod                          # Go module dependencies
├── go.sum                          # Dependency checksums
└── README.md                       # Project documentation
```

## Installation & Setup

### Prerequisites

- Go 1.24.6 or later
- MySQL 5.7 or later
- Git

### Database Setup

1. Install and start MySQL server
2. Create a database named `bookstore`:
   ```sql
   CREATE DATABASE bookstore;
   ```
3. Update database credentials in `pkg/config/app.go` if needed:
   ```go
   // Default connection string: "root:work@/bookstore?charset=utf8&parseTime=True&loc=Local"
   ```

### Application Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/Ribhav-Singla/bookstore-go.git
   cd bookstore-go
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Build the application:
   ```bash
   go build .\cmd\main\main.go
   ```

4. Run the application:
   ```bash
   .\main.exe
   ```

The server will start on `http://localhost:8080`

## API Endpoints

### Book Model
```json
{
    "ID": 1,
    "CreatedAt": "2025-08-20T13:41:17.657+05:30",
    "UpdatedAt": "2025-08-20T13:41:17.657+05:30",
    "DeletedAt": null,
    "name": "The Silent Algorithm",
    "author": "Aarav Mehta",
    "publication": "TechLeaf Publishers"
}
```

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET    | `/book/` | Get all books |
| GET    | `/book/{id}` | Get book by ID |
| POST   | `/book/` | Create a new book |
| PUT    | `/book/{id}` | Update book by ID |
| DELETE | `/book/{id}` | Delete book by ID |

### Example Requests

#### Create a Book
```bash
curl -X POST http://localhost:8080/book/ \
  -H "Content-Type: application/json" \
  -d '{
    "name": "The Silent Algorithm",
    "author": "Aarav Mehta",
    "publication": "TechLeaf Publishers"
  }'
```

#### Get All Books
```bash
curl -X GET http://localhost:8080/book/
```

#### Get Book by ID
```bash
curl -X GET http://localhost:8080/book/1
```

#### Update a Book
```bash
curl -X PUT http://localhost:8080/book/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Book Title",
    "author": "Updated Author",
    "publication": "Updated Publisher"
  }'
```

#### Delete a Book
```bash
curl -X DELETE http://localhost:8080/book/1
```

## Architecture

### Database Layer (`pkg/config/`)
- **app.go**: Handles database connection using GORM with MySQL driver
- Establishes connection pool and provides database instance to other layers

### Model Layer (`pkg/models/`)
- **book.go**: Defines the Book struct with GORM annotations
- Contains business logic for CRUD operations
- Handles database interactions and auto-migration

### Controller Layer (`pkg/controllers/`)
- **book-controller.go**: HTTP request handlers for all book operations
- Processes HTTP requests, calls appropriate model methods
- Returns JSON responses with proper HTTP status codes

### Route Layer (`pkg/routes/`)
- **bookstore-routes.go**: Defines API endpoints and maps them to controllers
- Uses Gorilla Mux for HTTP routing and URL parameter extraction

### Utility Layer (`pkg/utils/`)
- **utils.go**: Common utility functions
- Currently contains JSON request body parsing functionality

## Dependencies

- **github.com/gorilla/mux v1.8.1**: HTTP router and URL matcher
- **gorm.io/driver/mysql v1.6.0**: MySQL driver for GORM
- **gorm.io/gorm v1.30.1**: Object-Relational Mapping library

## Configuration

Database configuration is located in `pkg/config/app.go`. Update the connection string as needed:

```go
// Format: "username:password@/database_name?charset=utf8&parseTime=True&loc=Local"
d, err := gorm.Open(mysql.Open("root:work@/bookstore?charset=utf8&parseTime=True&loc=Local"), &gorm.Config{})
```

## Development

### Running in Development
```bash
go run .\cmd\main\main.go
```

### Building for Production
```bash
go build -o bookstore-api .\cmd\main\main.go
```

## Error Handling

The application includes basic error handling:
- Database connection errors will cause the application to panic on startup
- Invalid JSON parsing errors are logged to console
- Invalid book IDs return empty responses

## Future Enhancements

- [ ] Add input validation and error responses
- [ ] Implement authentication and authorization
- [ ] Add pagination for book listings
- [ ] Include search functionality
- [ ] Add unit and integration tests
- [ ] Implement graceful shutdown
- [ ] Add logging middleware
- [ ] Add API documentation with Swagger

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is open source and available under the [MIT License](LICENSE).

## Author

**Ribhav Singla** - [GitHub Profile](https://github.com/Ribhav-Singla)
