# Literary Lions Forum

## Overview

The Literary Lions Forum is a web-based platform designed to transform the chaotic paper-based discussions of the "Literary Lions" book club into a streamlined digital space. This forum enables users to engage in lively discussions, categorize posts, like/dislike content, and filter posts for a more organized and enriching experience.

## Features

### Core Functionality

- **User Authentication**:
  - Registration with unique email, username, and password.
  - Login with email and password.
  - Session management for persistent user access.
- **Communication**:
  - Registered users can create posts and comments.
  - Posts can be associated with categories.
  - All users (including non-registered) can view posts and comments.
- **Like/Dislike System**:
  - Registered users can like or dislike posts and comments.
  - Display of like/dislike counts for all users.
- **Post Filtering**:

  - Filter posts by category.
  - Registered users can filter by their created or liked posts.

- **Database Management**:

  - SQLite database for storing user data, posts, and comments.
  - Entity Relationship Diagram (ERD) to model database relationships.
  - SQL queries (CREATE, INSERT, SELECT) for data manipulation.

- **Docker Integration**:
  - Dockerfile for containerizing the application.
  - Build and run the application in a Docker container.
  - Clean management of Docker objects.

### Extra Features

- **Security**:
  - Password encryption using bcrypt or similar.
  - UUIDs for session management.
- **User Experience**:
  - Clear and navigable interface.
  - Informative and user-friendly error messages.
  - Search functionality and advanced filtering.
  - User profile pages.

## Getting Started

### Prerequisites

- Docker installed on your machine.
- Basic understanding of SQL and web development concepts.

### Installation

1. **Clone the Repository**:

   ```bash
   git clone <repository-url>
   cd literary-lions-forum
   ```

2. **Build the Docker Image**:

   ```bash
   docker build -t literary-lions-forum .
   ```

3. **Run the Container**:

   ```bash
   docker run -p 8080:8080 literary-lions-forum
   ```

4. **Access the Forum**:
   App: http://localhost:8080
   MailHog UI: http://localhost:8025

## Database Schema

The database includes tables for:

- **Users**: Stores user credentials and session data.
- **Posts**: Contains post content, categories, and author information.
- **Comments**: Stores comments linked to posts and users.
- **Likes/Dislikes**: Tracks user interactions with posts and comments.

Refer to the ERD for a detailed view of the relationships between these entities.
