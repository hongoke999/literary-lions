#

---

# TASK BREAKDOWN

---

---

## TECHNICAL OBJECTIVES

---

### 1. **Database Design and Integration**

#### Requirements

- Use SQLite and go-sqlite3 driver.
- Design DB using ERD.
- Use at least one `SELECT`, `CREATE`, and `INSERT` query.
- Store users, posts, and comments.

#### Components

- `database.go`, `schema.sql`, `models/`, `erd.png/pdf`

#### Tasks

- Install and import `go-sqlite3`.
- Design the ERD with clear entity relationships (Users, Posts, Comments, Categories, Likes).
- Create tables with SQL `CREATE` queries.
- Implement query functions: insert user/post/comment, fetch data with `SELECT`.
- Seed development data (optional).

---

### 2. **Authentication & Security**

#### Requirements

- Unique email/username validation.
- Password required.
- Login with email/password only.
- Detect invalid login and warn.
- Session via cookies (UUID-based).

#### Components

- `auth.go`, `user.go`, `bcrypt`, `sessions.go`, `auth_middleware.go`

#### Tasks

- Implement registration handler with email/username uniqueness check.
- Hash passwords using `bcrypt` before storage.
- Implement login handler with email + password check.
- Show warning messages for failed login.
- Generate UUID for new sessions; store in cookie.
- Implement session expiration logic.

---

### 3. **Forum Functionality**

#### Requirements

- Registered users: create posts/comments.
- All users: view content.
- Associate categories with posts.
- Like/dislike posts/comments (exclusive).
- Prevent empty content.

#### Components

- `post.go`, `comment.go`, `like.go`, `validators.go`, `templates/`

#### Tasks

- Build post/comment creation handlers.
- Validate input to reject empty posts/comments.
- Add logic for associating posts with categories.
- Add like/dislike endpoints; prevent both at once per user per item.
- Render posts and comments publicly.

---

### 4. **Filtering and User-Specific Views**

#### Requirements

- Filter by category.
- View created and liked posts.

#### Components

- `filter.go`, `user_posts.html`, query parameters

#### Tasks

- Implement category-based filter using SQL `WHERE`.
- Add route to display user’s own posts and likes.
- Pass filter parameters via GET queries or form inputs.
- Render filtered data in templates.

---

### 5. **Error Handling and Compliance**

#### Requirements

- Handle 4XX/5XX errors gracefully.
- Use correct HTTP methods and status codes.
- Avoid crashes and 404s.
- Use only allowed packages.

#### Components

- `error.go`, `logger.go`, middleware

#### Tasks

- Add centralized error handling middleware.
- Implement fallback 404 handler and recover middleware for 5XX.
- Ensure all endpoints use appropriate methods (e.g., GET, POST).
- Return proper HTTP status codes for each operation.
- Audit package usage and remove disallowed ones.

---

## INTERFACE & USER EXPERIENCE OBJECTIVES

---

### 6. **Frontend Usability**

#### Requirements

- Clear, intuitive UI.
- Easy to respond.
- Good category organization.
- Friendly error messages.
- Intuitive content filtering.

#### Components

- `style.css`, `layout.html`, `create_post.html`, `post_detail.html`, alerts/messages UI

#### Tasks

- Design and build navigation and category sidebar.
- Implement post and comment forms with helpful labels.
- Add error/success message blocks in templates.
- Organize post views by category visually.
- Add filter dropdowns or buttons.

---

### 7. **Navigation & Feedback**

#### Requirements

- Display accurate like/dislike counts.

#### Components

- `post_detail.html`, count displays

#### Tasks

- Count likes/dislikes per item via `JOIN` or subquery.
- Update templates to reflect correct counts.
- Optionally use AJAX or redirect-based refresh after liking/disliking.

---

### 8. **Optional Features (Bonus)**

#### Bonus Suggestions

- Search (with advanced filters).
- User profile pages.
- File/image uploads.
- Use feature toggles.

#### Components

- `search.go`, `profile.go`, `uploads/`, `config.go`

#### Tasks

- Build search logic (basic or full-text).
- Create user profile pages to show bio/posts.
- Implement file upload handler with validation (e.g., JPEG, PNG).
- Use CLI flags or env variables to enable/disable bonus features.

---

## DEPLOYMENT & DEVOPS OBJECTIVES

---

### 9. **Dockerization**

#### Requirements

- Dockerfile setup.
- Build and run image.
- Add Docker metadata.
- Clean up unused objects.

#### Components

- `Dockerfile`, `Makefile`, optional `docker-compose.yml`

#### Tasks

- Write Dockerfile (build Go binary, copy templates/static).
- Use `docker build` and `docker run` to test container.
- Tag images and add labels (e.g., `LABEL maintainer`).
- Write cleanup script or Docker prune command.

---

### 10. **Maintainability & Testing**

#### Requirements

- Functional tests for all features.
- Efficient SQL queries.
- Team review/testing process.

#### Components

- `tests/`, `testdata/`, manual checklist

#### Tasks

- Write Go tests: registration, login, post creation, filtering.
- Validate that SQL queries use `JOIN`s and indices properly.
- Coordinate testing sessions within the team.
- Collect feedback and track bugs/fixes in a changelog.

---

## SECURITY OBJECTIVES

---

### 11. **Password Encryption**

#### Requirements

- Store passwords securely using strong encryption.

#### Components

- `bcrypt`, `security.go`

#### Tasks

- Use `bcrypt.GenerateFromPassword()` during registration.
- Use `bcrypt.CompareHashAndPassword()` during login.

---

### 12. **Session Management**

#### Requirements

- Sessions with UUIDs via cookies.
- Multi-browser session support.

#### Components

- `sessions.go`, `cookies`

#### Tasks

- Generate UUID on login and store session in DB or in-memory.
- Set cookie with UUID + expiration.
- Ensure session works independently across tabs/browsers.
- Add session validation middleware to protect routes.

---
