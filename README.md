## PROJECT STRUCTURE

```
literary-lions-forum/
│
├── 📁 cmd/             # Entry point
│ └── main.go           # Initializes routes, DB, server
│
├── 📁 config/          # Config, flags, and constants
│ └── config.go
│
├── 📁 internal/
│ ├── 📁 auth/          # Authentication logic
│ │ ├── handler.go       # Register, login, logout
│ │ ├── session.go       # UUID session handling
│ │ └── password.go      # bcrypt encryption
│ │
│ ├── 📁 db/            # DB connection and queries
│ │ ├── database.go
│ │ ├── schema.sql       # CREATE TABLE statements
│ │ └── seed.sql         # Optional seed data
│ │
│ ├── 📁 models/         # Go structs representing DB tables
│ │ ├── user.go
│ │ ├── post.go
│ │ ├── comment.go
│ │ └── category.go
│ │
│ ├── 📁 forum/           # Core forum features
│ │ ├── post.go            # Handlers for posts
│ │ ├── comment.go         # Handlers for comments
│ │ ├── like.go            # Like/dislike logic
│ │ └── filter.go          # Category, liked, and user-specific filtering
│ │
│ ├── 📁 middleware/       # Middleware (auth, error handling, logging)
│ │ ├── auth.go
│ │ ├── error.go
│ │ └── logger.go
│ │
│ ├── 📁 ui/                # HTML rendering
│ │ ├── template.go         # Template parsing & rendering helpers
│ │ ├── viewdata.go         # Common view structs
│ │ └── helpers.go          # Helper functions
│ │
│ └── 📁 utils/             # Misc utilities and validators
│ └── validators.go
│
├── 📁 templates/           # HTML templates (Go templates)
│ ├── layout.html           # Base layout
│ ├── home.html
│ ├── login.html
│ ├── register.html
│ ├── post_list.html
│ ├── post_detail.html
│ ├── create_post.html
│ ├── profile.html
│ └── error.html
│
├── 📁 static/               # Static assets (CSS, images)
│ ├── css/
│ │ └── style.css
│ └── uploads/                # Uploaded files/images (if enabled)
│
├── 📁 test/                 # Unit and integration tests
│ ├── auth_test.go
│ ├── post_test.go
│ ├── db_test.go
│ └── session_test.go
│
├── 📁 migrations/            # Database versioning (optional)
│ └── 001_create_schema.sql
│
├── Dockerfile                 # Defines Docker image
├── .dockerignore
├── go.mod
├── go.sum
├── Makefile                   # Common dev commands (e.g., test, build)
├── README.md
└── erd.png                    # Entity Relationship Diagram
```
