package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/docs"
)

const swaggerUI = `<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="utf-8"/>
	<title>hr-backend swagger</title>
	<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"/>
</head>
<body>
	<div id="swagger-ui"></div>
	<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
	<script>
		window.onload = function () {
			window.ui = SwaggerUIBundle({
				url: "/openapi.yaml",
				dom_id: "#swagger-ui"
			});
		};
	</script>
</body>
</html>`

func (h *Handler) swaggerUI(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerUI))
}

func (h *Handler) openAPISpec(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml", docs.OpenAPI)
}
