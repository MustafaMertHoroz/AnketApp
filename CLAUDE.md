# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

AnketApp is a Twitter-like social media application with polls as a core feature. It uses a client-server architecture with:
- **Backend**: Go/Gin REST API with PostgreSQL database and GORM ORM
- **Frontend**: React TypeScript SPA with React Router v7
- **Storage**: Dual support for local file storage and Supabase cloud storage
- **Language**: Turkish-focused UI with English technical documentation

## Essential Commands

### Backend Development
```bash
cd backend

# Run the server (port 8080)
make run

# Run with hot reload (requires air installed)
make dev

# Run tests
make test

# Generate/update Swagger documentation
make swagger

# Build production binary
make build

# Download dependencies
make deps

# Clean build artifacts
make clean
```

### Frontend Development
```bash
cd frontend

# Install dependencies
npm install

# Start development server (port 3000)
npm start

# Run tests (interactive mode)
npm test

# Build for production
npm build
```

### Environment Setup

#### Backend (.env)
```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=1234                    # Default for development
DB_NAME=social_media_db            # Default database name
SERVER_PORT=8080

# Optional Supabase Storage (uncomment to use cloud storage)
# SUPABASE_URL=https://your-project.supabase.co
# SUPABASE_API_KEY=your-anon-key
# SUPABASE_BUCKET_NAME=anketapp-images
```

#### Frontend (.env)
```bash
REACT_APP_API_URL=http://localhost:8080/api/v1
# Optional Supabase (if using cloud storage)
# REACT_APP_SUPABASE_URL=your_supabase_project_url
# REACT_APP_SUPABASE_ANON_KEY=your_supabase_anon_key
```

### Database Setup
- **Database**: PostgreSQL (defaults to `social_media_db`)
- **Default credentials**: postgres/1234
- **Auto-migration**: Models migrate automatically on startup via GORM
- **Custom migrations**: Applied via `internal/database/migrations.go`
- **Seeding**: Attributes system seeds on first run (8 categories with ~100+ attributes)
- **Transaction support**: Used for complex operations like poll creation

## Architecture Overview

### Backend Structure
```
backend/
├── cmd/server/main.go        # Entry point, server initialization
├── internal/
│   ├── config/              # Environment configuration
│   ├── database/            # DB connection, migrations, seeding
│   ├── handlers/            # HTTP request handlers (one file per domain)
│   ├── models/              # GORM models + request/response structs
│   └── services/            # Business logic layer
├── docs/                    # Auto-generated Swagger docs
└── uploads/                 # Local file storage (avatars/, posts/, polls/)
```

### Frontend Structure
```
frontend/src/
├── pages/                   # Route components (LoginPage, HomePage, etc.)
├── components/              # Reusable UI components by domain
│   ├── attributes/         # Attribute selection UI
│   ├── communities/        # Community management
│   ├── polls/             # Poll creation/display
│   └── posts/             # Post creation/display
├── services/               # API service layer (Axios)
├── config/                 # Configuration (API base URL)
└── utils/                  # Utility functions and helpers
```

## API Patterns

### Base Structure
- **Base Path**: `/api/v1/`
- **Authentication**: Username-based via `X-Username` header
- **Swagger UI**: http://localhost:8080/swagger/index.html

### Endpoint Organization
```
/api/v1/
├── /auth/           # Login, register, logout
├── /users/          # Profile, follow/unfollow, privacy settings
├── /posts/          # CRUD, retweet, quote, like
├── /polls/          # CRUD, vote, results, demographics
├── /communities/    # CRUD, join/leave, member management
├── /attributes/     # User attributes system
└── /comments/       # Comments on posts/polls
```

### Response Patterns
- Consistent JSON structure with appropriate HTTP status codes
- Pagination uses `page` query parameter
- File uploads use multipart form data
- Error responses include descriptive messages

## Key Implementation Details

### Authentication Flow
1. **Registration**: Username + birth date + gender (no password)
2. **Login**: Returns user object with ID
3. **Storage**: User stored in localStorage (frontend)
4. **API Calls**: Include `X-Username` header for authenticated requests
5. **Logout**: Clears localStorage

### Posts System
- **Character limit**: 280 characters
- **Image support**: Single image per post
- **Retweet/Quote**: Sharing with optional commentary
- **Community posts**: Can be associated with communities

### Polls System
- **Options**: 2-6 choices per poll
- **Privacy**: Public or private (with share links)
- **Voting**: One vote per user, can change vote
- **Demographics**: Filter results by user attributes
- **Time limits**: Optional expiration date

### Attributes System
- **Categories**: Profession, Age, Hobbies, Interests, Education, Relationship, Personality, Country
- **Mandatory**: Users must set attributes after registration (can skip if desired)
- **Age calculation**: Automatically set based on birth date
- **Poll filtering**: Enable demographic analysis of poll results
- **Icons & colors**: Each category has associated UI elements
- **Seeding**: ~100+ predefined attributes across 8 categories

### File Upload Handling
- **Dual storage**: Local (`/uploads/`) or Supabase (configured via env)
- **Organization**: Separate directories for avatars, posts, polls  
- **Naming pattern**: `{type}_{timestamp}_{uuid}.{extension}`
- **Storage service**: Abstracted interface supporting both local and cloud
- **Automatic selection**: Chooses storage based on environment configuration
- **Supported formats**: Common image formats (jpg, png, gif)

### Privacy Controls
- **Profile privacy**: Public/Followers/Private
- **Poll privacy**: Public or private with share links (crypto/rand generated)
- **Community privacy**: Public or private communities
- **Share links**: Unique URLs for accessing private polls

## Development Workflow

### API Development
1. Modify handlers in `backend/internal/handlers/`
2. Update models in `backend/internal/models/` if needed
3. Run `make swagger` to regenerate documentation
4. Test via Swagger UI at http://localhost:8080/swagger/index.html

### Frontend Development
1. API services are in `frontend/src/services/`
2. Pages handle routing and state management
3. Components are domain-organized and reusable
4. API base URL configured in `src/config/api.ts`

### Database Changes
1. Add/modify models in `internal/models/`
2. Add model to AutoMigrate call in `internal/database/db.go`
3. For custom migrations, update `internal/database/migrations.go`
4. Database auto-migrates on server startup

### Testing Approach
- **Backend**: `make test` runs Go tests
- **Frontend**: `npm test` runs Jest with React Testing Library
- **API Testing**: Use Swagger UI for manual testing
- **Integration**: Test frontend-backend integration locally
- **Test scripts**: Shell scripts available for poll testing (`test_poll_creation.sh`, `test_private_poll.sh`)

## Important Implementation Notes

- **No authentication tokens**: Uses simple session approach with username (no passwords)
- **CORS configured**: Allows localhost:3000 (frontend) to access API
- **File storage**: Files stored locally or in Supabase, not in database
- **Auto-migration**: Database schema updates automatically on startup
- **Attribute seeding**: Initial attribute data populated on first run via `internal/database/seeder.go`
- **Image formats**: Supports common formats (jpg, png, gif)
- **Community roles**: Owner/Moderator/Member hierarchy implemented
- **Poll demographics**: Results can be filtered by any user attribute category
- **Quote tweets**: Implemented with `quote_content` field on posts
- **Transaction usage**: Complex operations use database transactions for consistency
- **Soft deletes**: GORM's DeletedAt field used for logical deletion

## Advanced Features

### Social Features
- **Quote tweets**: Posts can quote other posts with additional commentary
- **Community posts/polls**: Content can be associated with communities
- **Follow system**: Users can follow/unfollow with privacy controls
- **Comments**: Supported on both posts and polls

### Poll Features
- **Private polls**: Share via unique generated links
- **Vote changing**: Users can update their vote
- **Demographic filtering**: View results by any user attribute
- **Community polls**: Polls can be community-specific
- **Expiration**: Optional time limits on polls

### Database Patterns
- **Custom migrations**: Schema changes handled via migrations.go
- **Transactions**: Used for multi-table operations
- **Foreign keys**: Proper relationships between entities
- **Unique constraints**: On usernames, share links, etc.
- **Database creation**: Auto-creates database if not exists on startup

## Testing & Quality

- **Backend tests**: `make test` configured but no test files implemented yet
- **Frontend tests**: Jest/RTL configured with placeholder test
- **API testing**: Manual testing via Swagger UI
- **Shell scripts**: Test scripts for poll functionality in backend/

## Known Gaps

- No formal test suite (backend or frontend)
- No CI/CD pipeline configured
- No Docker/containerization setup
- No production deployment documentation
- No rate limiting or security middleware
- No logging/monitoring infrastructure