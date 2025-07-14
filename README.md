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
   docker compose up -d --build
   ```

4. **Access the Forum**:

- App: http://localhost:8080
- MailHog UI: http://localhost:8025

5. **MailHog UI**:

- MailHog is an open-source email testing tool designed primarily for development and testing environments. Its main purpose is to capture and display emails sent from applications without actually sending them to real email addresses.

- The App is configured to send mail to MailHog, for email verification.
