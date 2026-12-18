package hooks

import (
	"net/http"
	"strings"
	"time"

	"facet/services"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"
)

func RegisterTestimonialHooks(app *pocketbase.PocketBase, testimonial *services.TestimonialService, rl *services.RateLimitService) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {

		se.Router.POST("/api/testimonials/requests", func(e *core.RequestEvent) error {
			var req struct {
				Label          string  `json:"label"`
				CustomMessage  string  `json:"custom_message"`
				RecipientName  string  `json:"recipient_name"`
				RecipientEmail string  `json:"recipient_email"`
				ExpiresAt      *string `json:"expires_at"`
				MaxUses        int     `json:"max_uses"`
				List           string  `json:"list"`
			}

			if err := e.BindBody(&req); err != nil {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
			}

			rawToken, err := testimonial.GenerateToken()
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
			}

			tokenHMAC := testimonial.HMACToken(rawToken)
			tokenPrefix := testimonial.TokenPrefix(rawToken)

			collection, err := app.FindCollectionByNameOrId("testimonial_requests")
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "collection not found"})
			}

			record := core.NewRecord(collection)
			record.Set("token_hash", tokenHMAC)
			record.Set("token_prefix", tokenPrefix)
			record.Set("label", req.Label)
			record.Set("custom_message", req.CustomMessage)
			record.Set("recipient_name", req.RecipientName)
			record.Set("recipient_email", req.RecipientEmail)
			record.Set("list", req.List)
			record.Set("is_active", true)
			record.Set("use_count", 0)

			if req.ExpiresAt != nil && *req.ExpiresAt != "" {
				expiresAt, err := time.Parse("2006-01-02T15:04", *req.ExpiresAt)
				if err != nil {
					expiresAt, err = time.Parse(time.RFC3339, *req.ExpiresAt)
				}
				if err != nil {
					return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid expiration date format"})
				}
				record.Set("expires_at", expiresAt)
			}

			if req.MaxUses > 0 {
				record.Set("max_uses", req.MaxUses)
			}

			if err := app.Save(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save request"})
			}

			return e.JSON(http.StatusOK, map[string]interface{}{
				"id":    record.Id,
				"token": rawToken,
				"label": req.Label,
			})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.GET("/api/testimonials/lists", func(e *core.RequestEvent) error {
			// Distinct, non-empty list labels across requests and testimonials, so
			// the admin can offer an autocomplete of lists already in use (#283).
			seen := map[string]bool{}
			lists := []string{}
			for _, table := range []string{"testimonial_requests", "testimonials"} {
				records, err := app.FindRecordsByFilter(table, "list != ''", "list", 500, 0)
				if err != nil {
					continue
				}
				for _, r := range records {
					if l := r.GetString("list"); l != "" && !seen[l] {
						seen[l] = true
						lists = append(lists, l)
					}
				}
			}
			return e.JSON(http.StatusOK, map[string]interface{}{"lists": lists})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.GET("/api/testimonials/requests", func(e *core.RequestEvent) error {
			records, err := app.FindRecordsByFilter(
				"testimonial_requests",
				"1=1",
				"-created",
				100,
				0,
			)
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch requests: " + err.Error()})
			}

			var result []map[string]interface{}
			for _, r := range records {
				result = append(result, map[string]interface{}{
					"id":              r.Id,
					"label":           r.GetString("label"),
					"custom_message":  r.GetString("custom_message"),
					"recipient_name":  r.GetString("recipient_name"),
					"recipient_email": r.GetString("recipient_email"),
					"list":            r.GetString("list"),
					"expires_at":      r.GetDateTime("expires_at"),
					"max_uses":        r.GetInt("max_uses"),
					"use_count":       r.GetInt("use_count"),
					"is_active":       r.GetBool("is_active"),
					"created":         r.GetDateTime("created"),
				})
			}

			return e.JSON(http.StatusOK, result)
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.DELETE("/api/testimonials/requests/{id}", func(e *core.RequestEvent) error {
			id := e.Request.PathValue("id")
			record, err := app.FindRecordById("testimonial_requests", id)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "request not found"})
			}

			if err := app.Delete(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete request"})
			}

			return e.JSON(http.StatusOK, map[string]string{"status": "deleted"})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		// Regenerate token for an existing request (issue #284)
		se.Router.POST("/api/testimonials/requests/{id}/regenerate", func(e *core.RequestEvent) error {
			id := e.Request.PathValue("id")
			record, err := app.FindRecordById("testimonial_requests", id)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "request not found"})
			}

			// Generate new token
			rawToken, err := testimonial.GenerateToken()
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
			}

			tokenHMAC := testimonial.HMACToken(rawToken)
			tokenPrefix := testimonial.TokenPrefix(rawToken)

			// Update the record with new token
			record.Set("token_hash", tokenHMAC)
			record.Set("token_prefix", tokenPrefix)

			if err := app.Save(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save request"})
			}

			return e.JSON(http.StatusOK, map[string]interface{}{
				"id":    record.Id,
				"token": rawToken,
				"label": record.GetString("label"),
			})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.GET("/api/testimonials/request/{token}", RateLimitMiddleware(rl, "moderate")(func(e *core.RequestEvent) error {
			token := e.Request.PathValue("token")
			invalidResponse := services.TestimonialRequestValidation{
				Valid: false,
				Error: "invalid token",
			}

			tokenHMAC := testimonial.HMACToken(token)
			record, err := app.FindFirstRecordByFilter(
				"testimonial_requests",
				"token_hash = {:hash} && is_active = true",
				map[string]interface{}{"hash": tokenHMAC},
			)
			if err != nil || record == nil {
				return e.JSON(http.StatusOK, invalidResponse)
			}

			expiresAt := record.GetDateTime("expires_at")
			if !expiresAt.IsZero() && time.Now().After(expiresAt.Time()) {
				return e.JSON(http.StatusOK, invalidResponse)
			}

			useCount := record.GetInt("use_count")
			maxUses := record.GetInt("max_uses")
			if maxUses > 0 && useCount >= maxUses {
				return e.JSON(http.StatusOK, invalidResponse)
			}

			profile, _ := app.FindFirstRecordByFilter("profile", "1=1", nil)
			var profileName, profileHeadline, profileAvatar string
			if profile != nil {
				profileName = profile.GetString("name")
				profileHeadline = profile.GetString("headline")
				if avatar := profile.GetString("avatar"); avatar != "" {
					profileAvatar = "/api/files/profile/" + profile.Id + "/" + avatar
				}
			}

			return e.JSON(http.StatusOK, map[string]interface{}{
				"valid":            true,
				"request_id":       record.Id,
				"label":            record.GetString("label"),
				"custom_message":   record.GetString("custom_message"),
				"recipient_name":   record.GetString("recipient_name"),
				"profile_name":     profileName,
				"profile_headline": profileHeadline,
				"profile_avatar":   profileAvatar,
			})
		}))

		se.Router.POST("/api/testimonials/submit", RateLimitMiddleware(rl, "strict")(func(e *core.RequestEvent) error {
			// Check content type to determine parsing method
			contentType := e.Request.Header.Get("Content-Type")
			isMultipart := strings.HasPrefix(contentType, "multipart/form-data")

			var req services.TestimonialSubmission

			if isMultipart {
				// Parse multipart form (max 5MB for photo)
				if err := e.Request.ParseMultipartForm(5 << 20); err != nil {
					return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid multipart form"})
				}
				req.RequestToken = e.Request.FormValue("request_token")
				req.Content = e.Request.FormValue("content")
				req.Relationship = e.Request.FormValue("relationship")
				req.Project = e.Request.FormValue("project")
				req.AuthorName = e.Request.FormValue("author_name")
				req.AuthorTitle = e.Request.FormValue("author_title")
				req.AuthorCompany = e.Request.FormValue("author_company")
				req.AuthorWebsite = e.Request.FormValue("author_website")
			} else {
				// Parse JSON body
				if err := e.BindBody(&req); err != nil {
					return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
				}
			}

			if req.AuthorName == "" || req.Content == "" {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "author_name and content are required"})
			}

			var requestRecord *core.Record
			if req.RequestToken != "" {
				tokenHMAC := testimonial.HMACToken(req.RequestToken)
				requestRecord, _ = app.FindFirstRecordByFilter(
					"testimonial_requests",
					"token_hash = {:hash} && is_active = true",
					map[string]interface{}{"hash": tokenHMAC},
				)

				if requestRecord != nil {
					expiresAt := requestRecord.GetDateTime("expires_at")
					if !expiresAt.IsZero() && time.Now().After(expiresAt.Time()) {
						requestRecord = nil
					}

					if requestRecord != nil {
						useCount := requestRecord.GetInt("use_count")
						maxUses := requestRecord.GetInt("max_uses")
						if maxUses > 0 && useCount >= maxUses {
							requestRecord = nil
						}
					}
				}
			}

			collection, err := app.FindCollectionByNameOrId("testimonials")
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "collection not found"})
			}

			record := core.NewRecord(collection)
			record.Set("content", req.Content)
			record.Set("relationship", req.Relationship)
			record.Set("project", req.Project)
			record.Set("author_name", req.AuthorName)
			record.Set("author_title", req.AuthorTitle)
			record.Set("author_company", req.AuthorCompany)
			record.Set("author_website", req.AuthorWebsite)
			record.Set("verification_method", "none")
			record.Set("status", "pending")
			record.Set("submitted_at", time.Now())
			record.Set("featured", false)
			record.Set("sort_order", 0)

			// Handle optional author photo upload
			if isMultipart {
				_, fileHeader, err := e.Request.FormFile("author_photo")
				if err == nil && fileHeader != nil {
					// Validate file type (images only)
					contentType := fileHeader.Header.Get("Content-Type")
					if strings.HasPrefix(contentType, "image/") {
						// Validate file size (max 2MB)
						if fileHeader.Size <= 2<<20 {
							fsFile, err := filesystem.NewFileFromMultipart(fileHeader)
							if err == nil {
								record.Set("author_photo", fsFile)
							}
						}
					}
				}
			}

			if requestRecord != nil {
				record.Set("request_id", requestRecord.Id)
				// Inherit the list the request was created under (#283), so approved
				// testimonials surface automatically on facets pointed at that list.
				record.Set("list", requestRecord.GetString("list"))

				requestRecord.Set("use_count", requestRecord.GetInt("use_count")+1)
				app.Save(requestRecord)
			}

			if err := app.Save(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save testimonial"})
			}

			// Send email notification to admins (non-blocking, best-effort)
			// Links in email use the configured address, never the Host header.
			notifyBaseURL := publicAppURL(app)
			services.SafeGo(app, "email-notification", func() {
				services.SendTestimonialNotification(app, record, requestRecord, notifyBaseURL)
			})

			return e.JSON(http.StatusOK, map[string]interface{}{
				"id":     record.Id,
				"status": "pending",
			})
		}))

		se.Router.GET("/api/testimonials", func(e *core.RequestEvent) error {
			status := e.Request.URL.Query().Get("status")

			var records []*core.Record
			var err error

			if status != "" {
				records, err = app.FindRecordsByFilter(
					"testimonials",
					"status = {:status}",
					"-created",
					100,
					0,
					map[string]interface{}{"status": status},
				)
			} else {
				records, err = app.FindRecordsByFilter(
					"testimonials",
					"1=1",
					"-created",
					100,
					0,
				)
			}
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch testimonials: " + err.Error()})
			}

			var result []map[string]interface{}
			for _, r := range records {
				result = append(result, map[string]interface{}{
					"id":                      r.Id,
					"content":                 r.GetString("content"),
					"relationship":            r.GetString("relationship"),
					"project":                 r.GetString("project"),
					"author_name":             r.GetString("author_name"),
					"author_title":            r.GetString("author_title"),
					"author_company":          r.GetString("author_company"),
					"author_website":          r.GetString("author_website"),
					"author_photo":            r.GetString("author_photo"),
					"verification_method":     r.GetString("verification_method"),
					"verification_identifier": r.GetString("verification_identifier"),
					"verified_at":             r.GetDateTime("verified_at"),
					"status":                  r.GetString("status"),
					"visibility":              r.GetString("visibility"),
					"submitted_at":            r.GetDateTime("submitted_at"),
					"approved_at":             r.GetDateTime("approved_at"),
					"featured":                r.GetBool("featured"),
					"sort_order":              r.GetInt("sort_order"),
					"created":                 r.GetDateTime("created"),
				})
			}

			return e.JSON(http.StatusOK, result)
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.POST("/api/testimonials/{id}/approve", func(e *core.RequestEvent) error {
			id := e.Request.PathValue("id")
			record, err := app.FindRecordById("testimonials", id)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "testimonial not found"})
			}

			record.Set("status", "approved")
			record.Set("approved_at", time.Now())

			if err := app.Save(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to approve"})
			}

			return e.JSON(http.StatusOK, map[string]string{"status": "approved"})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.POST("/api/testimonials/{id}/reject", func(e *core.RequestEvent) error {
			id := e.Request.PathValue("id")
			record, err := app.FindRecordById("testimonials", id)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "testimonial not found"})
			}

			var req struct {
				Reason string `json:"reason"`
			}
			e.BindBody(&req)

			record.Set("status", "rejected")
			record.Set("rejected_at", time.Now())
			record.Set("rejection_reason", req.Reason)

			if err := app.Save(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to reject"})
			}

			return e.JSON(http.StatusOK, map[string]string{"status": "rejected"})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.PATCH("/api/testimonials/{id}", func(e *core.RequestEvent) error {
			id := e.Request.PathValue("id")
			record, err := app.FindRecordById("testimonials", id)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "testimonial not found"})
			}

			var req struct {
				Content    *string `json:"content"`
				Featured   *bool   `json:"featured"`
				SortOrder  *int    `json:"sort_order"`
				Status     *string `json:"status"`
				Visibility *string `json:"visibility"`
			}

			if err := e.BindBody(&req); err != nil {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
			}

			if req.Content != nil {
				record.Set("content", *req.Content)
			}
			if req.Featured != nil {
				record.Set("featured", *req.Featured)
			}
			if req.SortOrder != nil {
				record.Set("sort_order", *req.SortOrder)
			}
			if req.Status != nil {
				record.Set("status", *req.Status)
				if *req.Status == "approved" {
					record.Set("approved_at", time.Now())
				}
			}
			if req.Visibility != nil {
				record.Set("visibility", *req.Visibility)
			}

			if err := app.Save(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update"})
			}

			return e.JSON(http.StatusOK, map[string]string{"status": "updated"})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.DELETE("/api/testimonials/{id}", func(e *core.RequestEvent) error {
			id := e.Request.PathValue("id")
			record, err := app.FindRecordById("testimonials", id)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "testimonial not found"})
			}

			if err := app.Delete(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete"})
			}

			return e.JSON(http.StatusOK, map[string]string{"status": "deleted"})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.GET("/api/testimonials/pending-count", func(e *core.RequestEvent) error {
			records, err := app.FindRecordsByFilter(
				"testimonials",
				"status = 'pending'",
				"",
				0,
				0,
			)
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to count"})
			}

			return e.JSON(http.StatusOK, map[string]int{"count": len(records)})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		se.Router.GET("/api/public/testimonials", func(e *core.RequestEvent) error {
			records, err := app.FindRecordsByFilter(
				"testimonials",
				"status = 'approved' && visibility = 'public'",
				"sort_order, -created",
				50,
				0,
			)
			if err != nil {
				return e.JSON(http.StatusOK, []interface{}{})
			}

			var result []map[string]interface{}
			for _, r := range records {
				item := map[string]interface{}{
					"id":             r.Id,
					"content":        r.GetString("content"),
					"relationship":   r.GetString("relationship"),
					"author_name":    r.GetString("author_name"),
					"author_title":   r.GetString("author_title"),
					"author_company": r.GetString("author_company"),
					// verification_identifier is the reviewer's email address, so
					// public pages only learn how a testimonial was verified.
					"verification_method": r.GetString("verification_method"),
					"featured":            r.GetBool("featured"),
				}

				if photo := r.GetString("author_photo"); photo != "" {
					item["author_photo"] = "/api/files/testimonials/" + r.Id + "/" + photo
				}

				result = append(result, item)
			}

			return e.JSON(http.StatusOK, result)
		})

		se.Router.POST("/api/testimonials/verify/email", RateLimitMiddleware(rl, "strict")(func(e *core.RequestEvent) error {
			if !app.Settings().SMTP.Enabled {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "email verification is not available"})
			}
			// The Host header is chosen by the sender, so a link built from it
			// could send the token to another site. Use the configured address.
			baseURL := publicAppURL(app)
			if baseURL == "" {
				app.Logger().Error("Testimonial verification refused: the application URL is not set.")
				return e.JSON(http.StatusServiceUnavailable, map[string]string{"error": "email verification is not available"})
			}

			var req struct {
				TestimonialID string `json:"testimonial_id"`
				Email         string `json:"email"`
			}

			if err := e.BindBody(&req); err != nil {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
			}

			if req.TestimonialID == "" || req.Email == "" {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "testimonial_id and email required"})
			}

			testimonialRecord, err := app.FindRecordById("testimonials", req.TestimonialID)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "testimonial not found"})
			}

			if testimonialRecord.GetString("verification_method") != "none" {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "testimonial already verified"})
			}

			rawToken, err := testimonial.GenerateToken()
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
			}

			tokenHMAC := testimonial.HMACToken(rawToken)

			collection, err := app.FindCollectionByNameOrId("email_verification_tokens")
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "collection not found"})
			}

			record := core.NewRecord(collection)
			record.Set("testimonial_id", req.TestimonialID)
			record.Set("email", req.Email)
			record.Set("token_hash", tokenHMAC)
			record.Set("expires_at", testimonial.EmailVerificationExpiry())

			if err := app.Save(record); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save verification token"})
			}

			verifyURL := baseURL + "/testimonial/verify/" + rawToken

			if err := services.SendVerificationEmail(app, req.Email, testimonialRecord.GetString("author_name"), verifyURL); err != nil {
				app.Logger().Error("Failed to send verification email", "error", err, "email", req.Email)
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to send verification email"})
			}

			return e.JSON(http.StatusOK, map[string]interface{}{
				"status": "verification_sent",
			})
		}))

		se.Router.GET("/api/testimonials/verify/email/{token}", func(e *core.RequestEvent) error {
			token := e.Request.PathValue("token")

			tokenHMAC := testimonial.HMACToken(token)
			verificationRecord, err := app.FindFirstRecordByFilter(
				"email_verification_tokens",
				"token_hash = {:hash}",
				map[string]interface{}{"hash": tokenHMAC},
			)
			if err != nil || verificationRecord == nil {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid or expired token"})
			}

			expiresAt := verificationRecord.GetDateTime("expires_at")
			if !expiresAt.IsZero() && time.Now().After(expiresAt.Time()) {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "token expired"})
			}

			if !verificationRecord.GetDateTime("verified_at").IsZero() {
				return e.JSON(http.StatusBadRequest, map[string]string{"error": "already verified"})
			}

			testimonialID := verificationRecord.GetString("testimonial_id")
			testimonialRecord, err := app.FindRecordById("testimonials", testimonialID)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "testimonial not found"})
			}

			email := verificationRecord.GetString("email")
			testimonialRecord.Set("verification_method", "email")
			testimonialRecord.Set("verification_identifier", email)
			testimonialRecord.Set("verified_at", time.Now())

			if err := app.Save(testimonialRecord); err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to verify"})
			}

			verificationRecord.Set("verified_at", time.Now())
			app.Save(verificationRecord)

			return e.JSON(http.StatusOK, map[string]string{"status": "verified"})
		})

		return se.Next()
	})
}
