# Base Project — Announcement Module

## Setup

```bash
go mod tidy      # downloads Fiber; requires internet access
go run main.go   # starts the server on :3000 once you've implemented the TODOs
```

No database, Docker, or credentials are required — storage is in-memory
(`module/announcement/repository/memory/repository.go`).

## What to build

Implement the announcement broadcast feature end to end, filling in every
function marked `TODO(candidate)` / `panic("not implemented")` across:

- `module/announcement/usecase/usecase.go`
- `module/announcement/repository/memory/repository.go`
- `module/announcement/delivery/http/handler.go`

Do **not** change the files under `module/announcement/domain/` — those
interfaces and structs are the contract your implementation must satisfy.

### Endpoints

**`POST /announcements`**
Body: `{"title": "...", "content": "...", "target_role": "student|lecturer|all"}`

- `title` is required, and must be 200 characters or fewer.
- `target_role` must be one of `student`, `lecturer`, `all`.
- On success: `201` with the created announcement.
- On validation failure: `400` with a clear error message.

**`GET /announcements?search=&target_role=&page=&size=`**

- `search`: case-insensitive substring match against `title`. Empty = no filter.
- `target_role`: exact match. Empty = no filter.
- `page`/`size`: standard pagination. `size` omitted or `0` means "return
  everything, no pagination."
- Response must include the list, the total matching count, and the total
  page count.

## What we're evaluating

- Correctness against the spec above, including the edge cases (empty
  `size`, empty `search`, invalid `target_role`, empty `title`).
- Whether validation logic stays in the usecase layer and SQL/storage-style
  logic stays in the repository layer — not mixed into the HTTP handler.
- Consistent, sensible error handling and HTTP status codes.
- Idiomatic Go (naming, error wrapping, avoiding unnecessary complexity).
- Bonus (not required): a unit test for the usecase layer.

## Submitting

Push to a private repo and share access, or zip the project (excluding
`go.sum`/module cache) and send it back within the 2-hour window.
