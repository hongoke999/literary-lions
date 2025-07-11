## PROJECT STRUCTURE



```

literary-lions-forum/

│
├── 📁 cmd/                 # Entry point
│ └── main.go               # Initializes routes, DB, server
│ 
├── 📁 data                 
│ └── literary-lions.db               
│
├── 📁 internal/
│ ├── 📁 auth/              # Authentication logic
│ │ ├── admin.go
│ │ ├── handler.go          # Register, login, logout
│ │ ├── session.go          # UUID session handling
│ │ └── password.go         # bcrypt encryption
│ │
│ ├── 📁 db/                # DB connection and queries
│ │ └── 📁 migrations/
│ │    ├── 000_init.up.sql
│ │    └── 000_init.down.sql
│ │ ├── database.go  
│ │ └── schema.sql
│ │
│ ├── 📁 errors/
│ │  └── errors.go
│ │
│ ├── 📁 forum/              # Core forum features
│ │ ├── post.go               # Handlers for posts
│ │ ├── comment.go            # Handlers for comments
│ │ ├── like.go               # Like/dislike logic
│ │ ├── profile.go
│ │ └── filter.go             # Category, liked, and user-specific filtering
│ │
│ ├── 📁 mail/
│ │  └── mailer.go
│ │
│ ├── 📁 middleware/          # Middleware (auth, error handling, logging)
│ │ ├── auth.go
│ │ ├── error.go
│ │ ├── admin.go
│ │ └── logger.go
│ │
│ ├── 📁 models/               # Go structs representing DB tables
│ │ ├── category.go
│ │ ├── comment.go
│ │ ├── like.go
│ │ ├── password_reset.go
│ │ ├── post.go
│ │ ├── user.go
│ │ └── verification.go
│ │
│ ├── 📁 router/
│ │  └── router.go
│ │
│ ├── 📁 ui/                    # HTML rendering
│ │  └── template.go            # Template parsing & rendering helpers
│ │
│ ├── 📁 utils/                 # Misc utilities and validators
│ │  ├── utils.go
│ │  └── validator.go
│ │
│ ├── 📁 static/                # Static assets (CSS, images)
│ │  ├── css/
│ │  │  └── style.css
│ │  └── uploads/                # Uploaded files/images (if enabled)
│ │
│ ├── 📁 templates/             # HTML templates (Go templates)
│ │  └── admin_dashboard.html
│ │  ├── create_post.html
│ │  ├── edit_comment.html
│ │  ├── error.html
│ │  ├── forgot_password_success.html
│ │  ├── forgot_password.html
│ │  ├── layout.html
│ │  ├── login.html
│ │  ├── post_detail.html
│ │  ├── post_list.html
│ │  ├── profile.html
│ │  ├── register_success.html
│ │  ├── register.html
│ │  ├── reset_password_success.html
│ │  ├── reset_password.html
│ │  └── verification_success.html
│ │
│ ├── 📁 test/
│ │  └── auth_test.go
│ │  ├── db_test.go
│ │  ├── post_test.go
│ │  └── session_test.go
│ │
│ ├── .dockerignore
│ ├── .env
│ ├── .env.example
│ ├── .gitignore
│ ├── docker-compose.prod.yml
│ ├── docker-compose.yml
│ ├── Dockerfile
│ ├── go.mod
│ ├── go.sum
│ ├── README.md
```
