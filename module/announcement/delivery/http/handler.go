package http

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"siakup-be-test-starter/module/announcement/domain"
)

type AnnouncementHandler struct {
	useCase domain.AnnouncementUseCase
}

func NewAnnouncementHandler(useCase domain.AnnouncementUseCase) *AnnouncementHandler {
	return &AnnouncementHandler{useCase: useCase}
}

// RegisterRoutes is already wired for you — you should not need to change this.
func (h *AnnouncementHandler) RegisterRoutes(app *fiber.App) {
	group := app.Group("/announcements")
	group.Get("/", h.GetList)
	group.Post("/", h.Create)
}

// apiResponse is a minimal envelope so the two handlers below have something
// consistent to return. Feel free to reshape it if you prefer, as long as it
// stays valid JSON with an obvious success/error indicator.
type apiResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// parsePagination is a small helper already provided: reads ?page= and
// ?size= query params (defaulting to page=1, size=0 i.e. "no pagination" if
// absent or invalid). You should not need to change this.
func parsePagination(c *fiber.Ctx) domain.Pagination {
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))
	if page <= 0 {
		page = 1
	}
	return domain.Pagination{Page: page, Size: size}
}

// GET /announcements?search=&target_role=&page=&size=
//
// TODO(candidate): read query params (search, target_role) plus pagination via
// parsePagination(c), call h.useCase.GetList, and return a 200 response whose
// `data` is the list and whose `meta` includes at least: total and total_pages.
func (h *AnnouncementHandler) GetList(c *fiber.Ctx) error {
	return c.Status(http.StatusNotImplemented).JSON(apiResponse{Success: false, Message: "not implemented"})
}

// POST /announcements
// Body: {"title": "...", "content": "...", "target_role": "student|lecturer|all"}
//
// TODO(candidate): parse the body into domain.CreateAnnouncementRequest, call
// h.useCase.Create, and return:
//   - 201 with the created announcement on success
//   - 400 with a clear message if the body is malformed or fails validation
func (h *AnnouncementHandler) Create(c *fiber.Ctx) error {
	return c.Status(http.StatusNotImplemented).JSON(apiResponse{Success: false, Message: "not implemented"})
}
