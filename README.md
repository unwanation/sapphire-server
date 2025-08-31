# Sapphire Server

This is a simple server for a roleplay AI chat with multiple characters, supporting streaming messages via SSE. It uses a SQLite database and the GORM library to interact with it. The server is written in Go and uses the Gin library for routing.

## Installation

To install the server, you just need to clone the repository and run `go build` in the project directory. This will create an executable file called `sapphire-server` that you can run.

## Configuration

The server can be configured using environment variables. The variables are:

-   `OPENAI_API_KEY`: The API key for the OpenAI API.
-   `OPENAI_API_ENDPOINT`: The endpoint for the OpenAI API (without protocol).
-   `HTTP_MODE`: If use HTTP protocol instead of default HTTPS (uses HTTP if parameter present and has any non-empty value).

## Usage

To start the server, just run the executable file. The server will listen on port 8080 by default.

The server has the following endpoints:

-   `GET /api/characters`: Returns a list of all the characters in the database.
-   `POST /api/characters`: Creates a new character in the database.
-   `GET /api/characters/:id`: Returns the character with the given ID.
-   `PUT /api/characters/:id`: Updates the character with the given ID.
-   `DELETE /api/characters/:id`: Deletes the character with the given ID.
-   `GET /api/chats`: Returns a list of all the chats in the database.
-   `POST /api/chats`: Creates a new chat in the database.
-   `GET /api/chats/:id`: Returns the chat with the given ID.
-   `PUT /api/chats/:id`: Updates the chat with the given ID.
-   `DELETE /api/chats/:id`: Deletes the chat with the given ID.
-   `GET /api/chats/:id/messages`: Returns a list of all the messages in the chat with the given ID.
-   `POST /api/chats/:id/messages`: Adds a new message to the chat with the given ID.

## License

This project is licensed under the MIT License. See the LICENSE file for more information.
