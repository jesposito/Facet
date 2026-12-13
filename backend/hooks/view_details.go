package hooks

import (
	"net/http"

	"facet/services"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func registerContentDetails(se *core.ServeEvent, app *pocketbase.PocketBase, crypto *services.CryptoService, share *services.ShareService, purchaseService *services.PurchaseService, rl *services.RateLimitService) {
	// Get public post by slug
	// Rate limited: normal tier (60/min)
	// Returns 404 for private, unlisted, draft, or non-existent posts
	se.Router.GET("/api/post/{slug}", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
		slug := e.Request.PathValue("slug")

		if slug == "" {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "post not found"})
		}

		// Use demo-aware collection name
		postsCollection := getTableName(app, "posts")

		// Find post by slug
		records, err := app.FindRecordsByFilter(
			postsCollection,
			"slug = {:slug}",
			"",
			1,
			0,
			map[string]interface{}{"slug": slug},
		)

		if err != nil || len(records) == 0 {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "post not found"})
		}

		post := records[0]

		visibility := post.GetString("visibility")
		isDraft := post.GetBool("is_draft")
		isAuthenticated := isSuperuser(e)

		if !isAuthenticated && ((visibility != "public" && visibility != "unlisted") || isDraft) &&
			!privateRecordOpensFromView(app, crypto, share, e, post, "posts", e.Request.URL.Query().Get("from")) {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "post not found"})
		}

		response := map[string]interface{}{
			"id":               post.Id,
			"title":            post.GetString("title"),
			"slug":             post.GetString("slug"),
			"excerpt":          post.GetString("excerpt"),
			"content":          post.GetString("content"),
			"tags":             post.Get("tags"),
			"published_at":     post.GetDateTime("published_at"),
			"created":          post.GetDateTime("created"),
			"updated":          post.GetDateTime("updated"),
			"visibility":       visibility,
			"is_draft":         isDraft,
			"is_authenticated": isAuthenticated,
			// `comments_enabled` drives whether the post detail page renders
			// the Comments section. Omitting it leaves the field undefined
			// on the frontend (falsy) so even posts with the toggle on show
			// no comment thread.
			"comments_enabled": post.GetBool("comments_enabled"),
		}
		// Whether files exist, never their names. A page with none skips the read.
		response["has_downloads"] = len(post.GetStringSlice("downloadable_files")) > 0
		if mediaRefs, ok := post.Get("media_refs").([]string); ok && len(mediaRefs) > 0 {
			response["media_refs"] = mediaRefs
			if expanded, err := fetchExternalMedia(app, mediaRefs); err == nil {
				response["media_refs_expand"] = expanded
			}
		}

		// Resolve cover image URL - prefer library URL over direct upload
		if libraryURL := post.GetString("cover_image_library_url"); libraryURL != "" {
			response["cover_image_url"] = libraryURL
			response["cover_image_large_url"] = libraryURL
			response["cover_image_thumb_url"] = libraryURL
		} else if coverImage := post.GetString("cover_image"); coverImage != "" {
			response["cover_image_url"] = fileURL(post.Collection().Id, post.Id, coverImage, "")
			response["cover_image_large_url"] = fileURL(post.Collection().Id, post.Id, coverImage, "thumb=1600x0")
			response["cover_image_thumb_url"] = fileURL(post.Collection().Id, post.Id, coverImage, "thumb=480x0")
		}

		// Fetch profile data for navigation context
		profileCollection := getTableName(app, "profile")
		profileRecords, err := app.FindRecordsByFilter(
			profileCollection,
			"visibility = 'public'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			profile := profileRecords[0]
			profileData := map[string]interface{}{
				"id":       profile.Id,
				"name":     profile.GetString("name"),
				"headline": profile.GetString("headline"),
			}
			if avatar := profile.GetString("avatar"); avatar != "" {
				profileData["avatar_url"] = "/api/files/" + profile.Collection().Id + "/" + profile.Id + "/" + avatar
			}
			response["profile"] = profileData
		}

		// Fetch previous and next posts for navigation
		// Previous post (published before this one)
		prevRecords, err := app.FindRecordsByFilter(
			postsCollection,
			"visibility = 'public' && is_draft = false && published_at < {:published_at}",
			"-published_at",
			1,
			0,
			map[string]interface{}{"published_at": post.GetDateTime("published_at").String()},
		)
		if err == nil && len(prevRecords) > 0 {
			prev := prevRecords[0]
			response["prev_post"] = map[string]interface{}{
				"slug":  prev.GetString("slug"),
				"title": prev.GetString("title"),
			}
		}

		// Next post (published after this one)
		nextRecords, err := app.FindRecordsByFilter(
			postsCollection,
			"visibility = 'public' && is_draft = false && published_at > {:published_at}",
			"published_at",
			1,
			0,
			map[string]interface{}{"published_at": post.GetDateTime("published_at").String()},
		)
		if err == nil && len(nextRecords) > 0 {
			next := nextRecords[0]
			response["next_post"] = map[string]interface{}{
				"slug":  next.GetString("slug"),
				"title": next.GetString("title"),
			}
		}

		gatePaidContent(post, response, newContentAccess(app, purchaseService, e))
		return e.JSON(http.StatusOK, response)
	}))

	// Get public project by slug
	// Rate limited: normal tier (60/min)
	// Returns 404 for private, unlisted, draft, or non-existent projects
	se.Router.GET("/api/project/{slug}", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
		slug := e.Request.PathValue("slug")
		fromViewSlug := e.Request.URL.Query().Get("from")

		if slug == "" {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "project not found"})
		}

		// Use demo-aware collection name
		projectsCollection := getTableName(app, "projects")

		// Find project by slug
		records, err := app.FindRecordsByFilter(
			projectsCollection,
			"slug = {:slug}",
			"",
			1,
			0,
			map[string]interface{}{"slug": slug},
		)

		if err != nil || len(records) == 0 {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "project not found"})
		}

		project := records[0]

		visibility := project.GetString("visibility")
		isDraft := project.GetBool("is_draft")
		isAuthenticated := isSuperuser(e)

		if !isAuthenticated && ((visibility != "public" && visibility != "unlisted") || isDraft) &&
			!privateRecordOpensFromView(app, crypto, share, e, project, "projects", fromViewSlug) {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "project not found"})
		}

		response := map[string]interface{}{
			"id":               project.Id,
			"title":            project.GetString("title"),
			"slug":             project.GetString("slug"),
			"summary":          project.GetString("summary"),
			"description":      project.GetString("description"),
			"experience":       project.Get("experience"),
			"tech_stack":       project.Get("tech_stack"),
			"links":            project.Get("links"),
			"categories":       project.Get("categories"),
			"is_featured":      project.GetBool("is_featured"),
			"visibility":       visibility,
			"is_draft":         isDraft,
			"is_authenticated": isAuthenticated,
			"comments_enabled": project.GetBool("comments_enabled"),
		}
		// Whether files exist, never their names. A page with none skips the read.
		response["has_downloads"] = len(project.GetStringSlice("downloadable_files")) > 0
		if mediaRefs, ok := project.Get("media_refs").([]string); ok && len(mediaRefs) > 0 {
			response["media_refs"] = mediaRefs
			if expanded, err := fetchExternalMedia(app, mediaRefs); err == nil {
				response["media_refs_expand"] = expanded
			}
		}

		// Expand related experience/education records for display on the
		// project page. Gating is applied inside fetchRelatedRecords so
		// private/draft items are never leaked on this public endpoint.
		if expIDs := relationIDs(project, "related_experience"); len(expIDs) > 0 {
			if expanded := fetchRelatedRecords(app, "experience", expIDs, []string{"title", "company", "location"}); len(expanded) > 0 {
				response["related_experience_expand"] = expanded
			}
		}
		if eduIDs := relationIDs(project, "related_education"); len(eduIDs) > 0 {
			if expanded := fetchRelatedRecords(app, "education", eduIDs, []string{"institution", "degree", "field"}); len(expanded) > 0 {
				response["related_education_expand"] = expanded
			}
		}

		// Resolve cover image URL - prefer library URL over direct upload
		if libraryURL := project.GetString("cover_image_library_url"); libraryURL != "" {
			response["cover_image_url"] = libraryURL
			response["cover_image_large_url"] = libraryURL
			response["cover_image_thumb_url"] = libraryURL
		} else if coverImage := project.GetString("cover_image"); coverImage != "" {
			response["cover_image_url"] = fileURL(project.Collection().Id, project.Id, coverImage, "")
			response["cover_image_large_url"] = fileURL(project.Collection().Id, project.Id, coverImage, "thumb=1600x0")
			response["cover_image_thumb_url"] = fileURL(project.Collection().Id, project.Id, coverImage, "thumb=480x0")
		}

		// Resolve media URLs
		if mediaField := project.Get("media"); mediaField != nil {
			var mediaFiles []string

			// Handle both []string and []interface{} types
			switch v := mediaField.(type) {
			case []string:
				mediaFiles = v
			case []interface{}:
				for _, item := range v {
					if str, ok := item.(string); ok {
						mediaFiles = append(mediaFiles, str)
					}
				}
			}

			if len(mediaFiles) > 0 {
				var mediaURLs []string
				for _, file := range mediaFiles {
					mediaURLs = append(mediaURLs, fileURL(project.Collection().Id, project.Id, file, "thumb=1600x0"))
				}
				response["media_urls"] = mediaURLs
			}
		}

		// Fetch profile data for navigation context
		profileCollection := getTableName(app, "profile")
		profileRecords, err := app.FindRecordsByFilter(
			profileCollection,
			"visibility = 'public'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			profile := profileRecords[0]
			profileData := map[string]interface{}{
				"id":       profile.Id,
				"name":     profile.GetString("name"),
				"headline": profile.GetString("headline"),
			}
			if avatar := profile.GetString("avatar"); avatar != "" {
				profileData["avatar_url"] = "/api/files/" + profile.Collection().Id + "/" + profile.Id + "/" + avatar
			}
			response["profile"] = profileData
		}

		gatePaidContent(project, response, newContentAccess(app, purchaseService, e))
		return e.JSON(http.StatusOK, response)
	}))

	// Get public talk by slug
	// Rate limited: normal tier (60/min)
	// Returns 404 for private, unlisted, draft, or non-existent talks
	se.Router.GET("/api/talk/{slug}", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
		slug := e.Request.PathValue("slug")

		if slug == "" {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "talk not found"})
		}

		// Use demo-aware collection name
		talksCollection := getTableName(app, "talks")

		// Find talk by slug
		records, err := app.FindRecordsByFilter(
			talksCollection,
			"slug = {:slug}",
			"",
			1,
			0,
			map[string]interface{}{"slug": slug},
		)

		if err != nil || len(records) == 0 {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "talk not found"})
		}

		talk := records[0]

		visibility := talk.GetString("visibility")
		isDraft := talk.GetBool("is_draft")
		isAuthenticated := isSuperuser(e)

		if !isAuthenticated && ((visibility != "public" && visibility != "unlisted") || isDraft) &&
			!privateRecordOpensFromView(app, crypto, share, e, talk, "talks", e.Request.URL.Query().Get("from")) {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "talk not found"})
		}

		response := map[string]interface{}{
			"id":                      talk.Id,
			"title":                   talk.GetString("title"),
			"slug":                    talk.GetString("slug"),
			"event":                   talk.GetString("event"),
			"event_url":               talk.GetString("event_url"),
			"date":                    talk.GetDateTime("date"),
			"location":                talk.GetString("location"),
			"description":             talk.GetString("description"),
			"slides_url":              talk.GetString("slides_url"),
			"video_url":               talk.GetString("video_url"),
			"cover_image_library_url": talk.GetString("cover_image_library_url"),
			"created":                 talk.GetDateTime("created"),
			"updated":                 talk.GetDateTime("updated"),
			"visibility":              visibility,
			"is_draft":                isDraft,
			"is_authenticated":        isAuthenticated,
			"comments_enabled":        talk.GetBool("comments_enabled"),
		}
		if mediaRefs, ok := talk.Get("media_refs").([]string); ok && len(mediaRefs) > 0 {
			response["media_refs"] = mediaRefs
			if expanded, err := fetchExternalMedia(app, mediaRefs); err == nil {
				response["media_refs_expand"] = expanded
			}
		}

		// Fetch profile data for navigation context
		profileCollection := getTableName(app, "profile")
		profileRecords, err := app.FindRecordsByFilter(
			profileCollection,
			"visibility = 'public'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			profile := profileRecords[0]
			profileData := map[string]interface{}{
				"id":       profile.Id,
				"name":     profile.GetString("name"),
				"headline": profile.GetString("headline"),
			}
			if avatar := profile.GetString("avatar"); avatar != "" {
				profileData["avatar_url"] = "/api/files/" + profile.Collection().Id + "/" + profile.Id + "/" + avatar
			}
			response["profile"] = profileData
		}

		// Fetch previous and next talks for navigation
		// Previous talk (before this one by date)
		if talkDate := talk.GetDateTime("date"); !talkDate.IsZero() {
			prevRecords, err := app.FindRecordsByFilter(
				talksCollection,
				"visibility = 'public' && is_draft = false && date < {:date}",
				"-date",
				1,
				0,
				map[string]interface{}{"date": talkDate.String()},
			)
			if err == nil && len(prevRecords) > 0 {
				prev := prevRecords[0]
				if prevSlug := prev.GetString("slug"); prevSlug != "" {
					response["prev_talk"] = map[string]interface{}{
						"slug":  prevSlug,
						"title": prev.GetString("title"),
					}
				}
			}

			// Next talk (after this one by date)
			nextRecords, err := app.FindRecordsByFilter(
				talksCollection,
				"visibility = 'public' && is_draft = false && date > {:date}",
				"date",
				1,
				0,
				map[string]interface{}{"date": talkDate.String()},
			)
			if err == nil && len(nextRecords) > 0 {
				next := nextRecords[0]
				if nextSlug := next.GetString("slug"); nextSlug != "" {
					response["next_talk"] = map[string]interface{}{
						"slug":  nextSlug,
						"title": next.GetString("title"),
					}
				}
			}
		}

		gatePaidContent(talk, response, newContentAccess(app, purchaseService, e))
		return e.JSON(http.StatusOK, response)
	}))
}
