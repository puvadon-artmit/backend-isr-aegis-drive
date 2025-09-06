package handlers

import (
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ArticleHandler struct {
	ArticleSrv services.ArticleService
}

func NewArticleHandler(insSrv services.ArticleService) *ArticleHandler {
	return &ArticleHandler{ArticleSrv: insSrv}
}

func (h *ArticleHandler) GetAllInsuranceCompanies(c *fiber.Ctx) error {
	insuranceCompanies, err := h.ArticleSrv.GetAllInsuranceCompanies()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *ArticleHandler) GetAllArticleAdminHandler(c *fiber.Ctx) error {
	insuranceCompanies, err := h.ArticleSrv.GetAllArticleAdmin()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve getAll article admin",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *ArticleHandler) UpdateArticleHandler(c *fiber.Ctx) error {
	articleID := c.Params("id")

	articleName := c.FormValue("ArticleName")
	articleStatus := c.FormValue("Status")
	articleType := c.FormValue("ArticleType")

	article, err := h.ArticleSrv.GetArticleByID(articleID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve article",
		})
	}

	updatedFields := map[string]interface{}{}
	if articleName != "" {
		updatedFields["article_name"] = articleName
	}
	if articleStatus != "" {
		updatedFields["status"] = articleStatus
	}
	if articleType != "" {
		updatedFields["article_type"] = articleType
	}

	file, err := c.FormFile("ArticleImage")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		if article.ArticleImage != "" {
			if err := h.ArticleSrv.DeleteOldImage(article.ArticleImage); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old image",
				})
			}
		}

		imageURL, err := h.ArticleSrv.UploadSignedUrlArticleImage(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
		updatedFields["article_image"] = imageURL
	}

	if err := h.ArticleSrv.UpdateArticle(articleID, updatedFields); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Article updated successfully",
	})
}

func (h *ArticleHandler) CreateArticle(c *fiber.Ctx) error {
	file, err := c.FormFile("ArticleImage")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Image file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read image file",
		})
	}
	defer fileData.Close()

	imageURL, err := h.ArticleSrv.UploadSignedUrlArticleImage(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload image",
		})
	}

	ArticleReq := models.ArticleResp{
		ArticleID:    uuid.New().String(),
		ArticleName:  c.FormValue("ArticleName"),
		ArticleType:  c.FormValue("ArticleType"),
		ArticleImage: imageURL,
	}

	err = h.ArticleSrv.CreateArticle(ArticleReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create insurance company",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Insurance company created successfully",
	})
}

func (h *ArticleHandler) GetArticlesByTypeHandler(c *fiber.Ctx) error {
	articleType := c.Query("type")
	pageStr := c.Query("page", "1")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid page number",
		})
	}

	articles, err := h.ArticleSrv.GetArticlesByType(articleType, page)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(articles)
}

func (h *ArticleHandler) GetArticlesByTypeNameHandler(c *fiber.Ctx) error {
	articleType := c.Query("type")

	articles, err := h.ArticleSrv.GetArticlesByTypeNameService(articleType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(articles)
}

func (h *ArticleHandler) CountArticlesByTypeHandler(c *fiber.Ctx) error {
	articleType := c.Query("type")
	if articleType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "missing article type",
		})
	}

	count, err := h.ArticleSrv.CountArticlesByType(articleType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"count": count,
	})

}

func (h *ArticleHandler) CreateContentArticleHandler(c *fiber.Ctx) error {
	var req models.ContentArticleResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to parse request",
		})
	}

	err := h.ArticleSrv.CreateContentArticle(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create content article",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Content article created successfully",
	})
}

func (h *ArticleHandler) GetArticlesByNameHandler(c *fiber.Ctx) error {
	articleName := c.Query("article_name")

	articles, err := h.ArticleSrv.GetArticlesByArticleName(articleName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(articles)
}

func (h *ArticleHandler) GetArticleByIDHandler(c *fiber.Ctx) error {
	articleID := c.Params("id")

	article, err := h.ArticleSrv.GetArticleByID(articleID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(article)
}

func (h *ArticleHandler) GetContentByIDHandler(c *fiber.Ctx) error {
	articleID := c.Params("id")

	article, err := h.ArticleSrv.GetContentByIDService(articleID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(article)
}

func (h *ArticleHandler) GetArticleConfigNamesHandler(c *fiber.Ctx) error {
	articleConfigNames, err := h.ArticleSrv.GetArticleConfigNames()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status": "error",
			"data":   "Failed to get Article config names",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":      "success",
		"ArticleType": articleConfigNames,
	})
}

func (h *ArticleHandler) UpdateContentByIDHandler(c *fiber.Ctx) error {
	articleID := c.Params("id")

	var requestBody struct {
		NewContentText string `json:"ContentText"`
	}

	if err := c.BodyParser(&requestBody); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	err := h.ArticleSrv.UpdateContentByIDService(articleID, requestBody.NewContentText)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "article updated successfully"})
}
