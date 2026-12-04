# Book Management REST API

A simple REST API developed using Go to retrieve book information
through HTTP GET endpoints.

## What I Built

- Created a health-check endpoint.
- Created an endpoint to retrieve all books.
- Implemented JSON responses.
- Added unit tests for API handlers.
- Used Go's standard net/http package.

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /health | Check API health |
| GET | /books | Retrieve all books |
| GET | /books/{id} | Retrieve a book by ID |

## Technologies Used

- Go
- REST API
- HTTP
- JSON
- Git
- GitHub
- VS Code

## How to Run

Clone the repository:

    git clone https://github.com/YOUR_GITHUB_USERNAME/book-api.git

Navigate into the project:

    cd book-api

Run the application:

    go run .

The server starts at:

    http://localhost:8080

## Run Tests

    go test ./...

## Example Response

GET /health

    {
      "status": "healthy"
    }

## Project Structure

    book-api/
    ├── .gitignore
    ├── go.mod
    ├── main.go
    ├── main_test.go
    ├── README.md
    └── LICENSE