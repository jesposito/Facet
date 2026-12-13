package hooks

import (
	"net/http"

	"facet/services"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func registerHomepage(se *core.ServeEvent, app *pocketbase.PocketBase, purchaseService *services.PurchaseService, rl *services.RateLimitService) {
	// Get homepage data (public content aggregation)
	// DEPRECATED: Use /api/default-view + /api/view/{slug}/data instead
	// Kept for backwards compatibility during migration
	// Rate limited: normal tier (60/min) to prevent scraping
	se.Router.GET("/api/homepage", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
		response := make(map[string]interface{})
		access := newContentAccess(app, purchaseService, e)

		// Track analytics for everyone but the owner (skip SSR internal requests)
		if !isSuperuser(e) && e.Request.Header.Get("X-Internal") != "true" {
			LogViewAccess(app, e, "homepage", "homepage", "")
		}

		settings, err := services.LoadSiteSettings(app)
		if err != nil {
			app.Logger().Warn("Failed to load site settings", "error", err)
		}
		if settings != nil && !settings.HomepageEnabled {
			response["homepage_enabled"] = false
			response["landing_page_message"] = settings.LandingPageMessage
			response["hide_login_button"] = settings.HideLoginButton
			response["site_cta_enabled"] = settings.SiteCtaEnabled
			response["footer_cta_enabled"] = settings.FooterCtaEnabled

			// Always include styling data for SSR (font pack, accent color)
			// even when homepage content is disabled
			styleRecords, styleErr := app.FindRecordsByFilter(
				getTableName(app, "profile"),
				"",
				"",
				1,
				0,
				nil,
			)
			if styleErr == nil && len(styleRecords) > 0 {
				p := styleRecords[0]
				response["profile"] = map[string]interface{}{
					"accent_color":     p.GetString("accent_color"),
					"custom_hex_color": p.GetString("custom_hex_color"),
					"font_pack":        p.GetString("font_pack"),
					"text_color":       p.GetString("text_color"),
				}
			}

			return e.JSON(http.StatusOK, response)
		}

		// Fetch profile - only public profiles appear on homepage
		// Use demo_profile table if demo mode is ON
		profileRecords, err := app.FindRecordsByFilter(
			getTableName(app, "profile"),
			"visibility = 'public'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			profile := profileRecords[0]
			profileData := map[string]interface{}{
				"id":              profile.Id,
				"name":            profile.GetString("name"),
				"headline":        profile.GetString("headline"),
				"location":        profile.GetString("location"),
				"summary":         profile.GetString("summary"),
				"contact_email":   profile.GetString("contact_email"),
				"contact_links":   profile.Get("contact_links"),
				"visibility":      profile.GetString("visibility"),
				"accent_color":    profile.GetString("accent_color"),
				"text_color":      profile.GetString("text_color"),
				"font_pack":       profile.GetString("font_pack"),
				"hero_layout":     profile.GetString("hero_layout"),
				"hero_spacing":    profile.GetString("hero_spacing"),
				"hero_bg_color":   profile.GetString("hero_bg_color"),
				"cta_text":        profile.GetString("cta_text"),
				"cta_url":         profile.GetString("cta_url"),
				"cta_button_text": profile.GetString("cta_button_text"),
			}

			// Include file URLs if present
			if heroImage := profile.GetString("hero_image"); heroImage != "" {
				profileData["hero_image_url"] = "/api/files/" + profile.Collection().Id + "/" + profile.Id + "/" + heroImage
			}
			if avatar := profile.GetString("avatar"); avatar != "" {
				profileData["avatar_url"] = "/api/files/" + profile.Collection().Id + "/" + profile.Id + "/" + avatar
			}

			response["profile"] = profileData
		} else {
		}

		// Fetch experience - only public items appear on homepage
		expEnabled, expSelectedItems, expConfigured := getSectionConfig(settings, "experience")
		if expEnabled {
			experienceRecords, err := app.FindRecordsByFilter(
				getTableName(app, "experience"),
				"visibility = 'public' && is_draft = false",
				"-sort_order,-start_date",
				100,
				0,
				nil,
			)
			if err == nil && len(experienceRecords) > 0 {
				experience := serializeRecords(experienceRecords, access)
				expCollectionID := experienceRecords[0].Collection().Id
				for i, e := range experience {
					// Prefer library URL over file upload
					if libraryURL, ok := e["company_logo_library_url"].(string); ok && libraryURL != "" {
						experience[i]["company_logo_url"] = libraryURL
					} else if companyLogo, ok := e["company_logo"].(string); ok && companyLogo != "" {
						if id, ok := e["id"].(string); ok {
							experience[i]["company_logo_url"] = fileURL(expCollectionID, id, companyLogo, "")
						}
					}
				}
				response["experience"] = filterBySelectedItemsWithDefault(experience, expSelectedItems, expConfigured)
			}
		}

		// Fetch projects - only public items appear on homepage
		projEnabled, projSelectedItems, projConfigured := getSectionConfig(settings, "projects")
		if projEnabled {
			projectRecords, err := app.FindRecordsByFilter(
				getTableName(app, "projects"),
				"visibility = 'public' && is_draft = false",
				"-is_featured,-sort_order",
				100,
				0,
				nil,
			)
			if err == nil && len(projectRecords) > 0 {
				projects := serializeRecords(projectRecords, access)
				projectCollectionID := projectRecords[0].Collection().Id
				// Add file URLs for cover images - prefer library URL over direct upload
				for i, p := range projects {
					if libraryURL, ok := p["cover_image_library_url"].(string); ok && libraryURL != "" {
						projects[i]["cover_image_url"] = libraryURL
						projects[i]["cover_image_large_url"] = libraryURL
						projects[i]["cover_image_thumb_url"] = libraryURL
					} else if coverImage, ok := p["cover_image"].(string); ok && coverImage != "" {
						if id, ok := p["id"].(string); ok {
							projects[i]["cover_image_url"] = fileURL(projectCollectionID, id, coverImage, "")
							projects[i]["cover_image_large_url"] = fileURL(projectCollectionID, id, coverImage, "thumb=1600x0")
							projects[i]["cover_image_thumb_url"] = fileURL(projectCollectionID, id, coverImage, "thumb=480x0")
						}
					}
				}
				response["projects"] = filterBySelectedItemsWithDefault(projects, projSelectedItems, projConfigured)
			}
		}

		// Fetch education - only public items appear on homepage
		eduEnabled, eduSelectedItems, eduConfigured := getSectionConfig(settings, "education")
		if eduEnabled {
			educationRecords, err := app.FindRecordsByFilter(
				getTableName(app, "education"),
				"visibility = 'public' && is_draft = false",
				"-sort_order,-end_date",
				100,
				0,
				nil,
			)
			if err == nil && len(educationRecords) > 0 {
				education := serializeRecords(educationRecords, access)
				eduCollectionID := educationRecords[0].Collection().Id
				for i, e := range education {
					// Prefer library URL over file upload
					if libraryURL, ok := e["institution_logo_library_url"].(string); ok && libraryURL != "" {
						education[i]["institution_logo_url"] = libraryURL
					} else if institutionLogo, ok := e["institution_logo"].(string); ok && institutionLogo != "" {
						if id, ok := e["id"].(string); ok {
							education[i]["institution_logo_url"] = fileURL(eduCollectionID, id, institutionLogo, "")
						}
					}
				}
				response["education"] = filterBySelectedItemsWithDefault(education, eduSelectedItems, eduConfigured)
			} else if err == nil {
				education := serializeRecords(educationRecords, access)
				response["education"] = filterBySelectedItemsWithDefault(education, eduSelectedItems, eduConfigured)
			}
		}

		// Fetch skills - only public items appear on homepage
		skillsEnabled, skillsSelectedItems, skillsConfigured := getSectionConfig(settings, "skills")
		if skillsEnabled {
			skillRecords, err := app.FindRecordsByFilter(
				getTableName(app, "skills"),
				"visibility = 'public'",
				"category,sort_order",
				200,
				0,
				nil,
			)
			if err == nil {
				skills := serializeRecords(skillRecords, access)
				// Skills carry their own per-category sort_order set by the
				// drag-and-drop reorder in admin/skills. Preserve that DB
				// order; treat selectedItems as a visibility filter only.
				// Fixes #259.
				response["skills"] = filterBySelectedItemsKeepOrder(skills, skillsSelectedItems, skillsConfigured)
			}
		}

		// Fetch posts - only public items appear on homepage
		postsEnabled, postsSelectedItems, postsConfigured := getSectionConfig(settings, "posts")
		if postsEnabled {
			postRecords, err := app.FindRecordsByFilter(
				getTableName(app, "posts"),
				"visibility = 'public' && is_draft = false",
				"-published_at",
				100,
				0,
				nil,
			)
			if err == nil {
				response["posts_total_count"] = len(postRecords)
				if len(postRecords) > 0 {
					posts := serializeRecords(postRecords, access)
					postCollectionID := postRecords[0].Collection().Id
					// Add file URLs for cover images - prefer library URL over direct upload
					for i, p := range posts {
						if libraryURL, ok := p["cover_image_library_url"].(string); ok && libraryURL != "" {
							posts[i]["cover_image_url"] = libraryURL
							posts[i]["cover_image_large_url"] = libraryURL
							posts[i]["cover_image_thumb_url"] = libraryURL
						} else if coverImage, ok := p["cover_image"].(string); ok && coverImage != "" {
							if id, ok := p["id"].(string); ok {
								posts[i]["cover_image_url"] = fileURL(postCollectionID, id, coverImage, "")
								posts[i]["cover_image_large_url"] = fileURL(postCollectionID, id, coverImage, "thumb=1600x0")
								posts[i]["cover_image_thumb_url"] = fileURL(postCollectionID, id, coverImage, "thumb=480x0")
							}
						}
					}
					response["posts"] = filterBySelectedItemsWithDefault(posts, postsSelectedItems, postsConfigured)
				}
			}
		}

		// Fetch talks - only public items appear on homepage
		talksEnabled, talksSelectedItems, talksConfigured := getSectionConfig(settings, "talks")
		if talksEnabled {
			talkRecords, err := app.FindRecordsByFilter(
				getTableName(app, "talks"),
				"visibility = 'public' && is_draft = false",
				"-sort_order,-date",
				100,
				0,
				nil,
			)
			if err == nil {
				response["talks_total_count"] = len(talkRecords)
				talks := serializeRecords(talkRecords, access)
				response["talks"] = filterBySelectedItemsWithDefault(talks, talksSelectedItems, talksConfigured)
			}
		}

		// Fetch certifications - only public items appear on homepage
		certsEnabled, certsSelectedItems, certsConfigured := getSectionConfig(settings, "certifications")
		if certsEnabled {
			certRecords, err := app.FindRecordsByFilter(
				getTableName(app, "certifications"),
				"visibility = 'public' && is_draft = false",
				"issuer,sort_order,-issue_date",
				100,
				0,
				nil,
			)
			if err == nil {
				certs := serializeRecords(certRecords, access)
				response["certifications"] = filterBySelectedItemsWithDefault(certs, certsSelectedItems, certsConfigured)
			}
		}

		// Fetch awards - only public items appear on homepage
		awardsEnabled, awardsSelectedItems, awardsConfigured := getSectionConfig(settings, "awards")
		if awardsEnabled {
			awardRecords, err := app.FindRecordsByFilter(
				getTableName(app, "awards"),
				"visibility = 'public' && is_draft = false",
				"-sort_order,-awarded_at",
				100,
				0,
				nil,
			)
			if err == nil {
				awards := serializeRecords(awardRecords, access)
				response["awards"] = filterBySelectedItemsWithDefault(awards, awardsSelectedItems, awardsConfigured)
			}
		}

		// Fetch custom content based on homepage settings
		if settings != nil && len(settings.HomepageCustomContent) > 0 {
			customContentCollection := getTableName(app, "custom_content")
			var customContentItems []map[string]interface{}

			for _, item := range settings.HomepageCustomContent {
				if !item.Enabled {
					continue
				}

				record, err := app.FindRecordById(customContentCollection, item.ID)
				if err != nil {
					continue
				}

				// Only include public, non-draft items
				if record.GetString("visibility") != "public" || record.GetBool("is_draft") {
					continue
				}

				contentItem := map[string]interface{}{
					"id":         record.Id,
					"title":      record.GetString("title"),
					"content":    record.GetString("content"),
					"sort_order": record.GetInt("sort_order"),
					"visibility": record.GetString("visibility"),
					"is_draft":   record.GetBool("is_draft"),
				}

				// Add cover image URL - prefer library URL over file upload
				if libraryURL := record.GetString("cover_image_library_url"); libraryURL != "" {
					contentItem["cover_image_url"] = libraryURL
					contentItem["cover_image_large_url"] = libraryURL
					contentItem["cover_image_thumb_url"] = libraryURL
				} else if coverImage := record.GetString("cover_image"); coverImage != "" {
					contentItem["cover_image_url"] = fileURL(record.Collection().Id, record.Id, coverImage, "")
					contentItem["cover_image_large_url"] = fileURL(record.Collection().Id, record.Id, coverImage, "thumb=1600x0")
					contentItem["cover_image_thumb_url"] = fileURL(record.Collection().Id, record.Id, coverImage, "thumb=480x0")
				}

				// Add media URLs if present
				if mediaField := record.Get("media"); mediaField != nil {
					var mediaFiles []string
					switch v := mediaField.(type) {
					case []string:
						mediaFiles = v
					case []interface{}:
						for _, m := range v {
							if str, ok := m.(string); ok {
								mediaFiles = append(mediaFiles, str)
							}
						}
					}
					if len(mediaFiles) > 0 {
						var mediaURLs []string
						for _, file := range mediaFiles {
							mediaURLs = append(mediaURLs, fileURL(record.Collection().Id, record.Id, file, ""))
						}
						contentItem["media_urls"] = mediaURLs
					}
				}

				// Add media_refs from library if present
				if mediaRefs, ok := record.Get("media_refs").([]string); ok && len(mediaRefs) > 0 {
					contentItem["media_refs"] = mediaRefs
					if expanded, err := fetchExternalMedia(app, mediaRefs); err == nil {
						contentItem["media_refs_expand"] = expanded
					}
				}

				gatePaidContent(record, contentItem, access)
				customContentItems = append(customContentItems, contentItem)
			}

			if len(customContentItems) > 0 {
				response["custom_content"] = customContentItems
			}
		}

		// Fetch testimonials - only approved and public/empty visibility appear on homepage
		testimonialsEnabled, testimonialsSelectedItems, testimonialsConfigured := getSectionConfig(settings, "testimonials")
		if testimonialsEnabled {
			// Optional per-section list filter (#283): when a list is set, only
			// approved testimonials collected under it are eligible. Empty => all.
			testimonialsFilter := "status = 'approved' && (visibility = 'public' || visibility = '')"
			var testimonialsParams dbx.Params
			testimonialsList := getSectionList(settings, "testimonials")
			if testimonialsList != "" {
				testimonialsFilter += " && list = {:list}"
				testimonialsParams = dbx.Params{"list": testimonialsList}
			}
			testimonialRecords, err := app.FindRecordsByFilter(
				getTableName(app, "testimonials"),
				testimonialsFilter,
				"-featured,-sort_order",
				100,
				0,
				testimonialsParams,
			)
			if err == nil {
				testimonials := serializeRecords(testimonialRecords, access)
				// With a list set and no explicit picks, auto-show every approved
				// testimonial from that list (#283: show automatically once approved).
				// Once specific items are picked, those drive display (deselect-to-hide).
				if testimonialsList != "" && len(testimonialsSelectedItems) == 0 {
					response["testimonials"] = testimonials
				} else {
					response["testimonials"] = filterBySelectedItemsWithDefault(testimonials, testimonialsSelectedItems, testimonialsConfigured)
				}
			}
		}

		// Contacts use view_visibility; contactVisibleInView filters restrictions below.
		contactsEnabled, contactsSelectedItems, contactsConfigured := getSectionConfig(settings, "contacts")
		if contactsEnabled {
			contactRecords, err := app.FindRecordsByFilter(
				getTableName(app, "contact_methods"),
				"",
				"-is_primary,-sort_order",
				100,
				0,
				nil,
			)
			if err == nil {
				var visibleContacts []*core.Record
				for _, contact := range contactRecords {
					if contactVisibleInView(contact, "") {
						visibleContacts = append(visibleContacts, contact)
					}
				}
				contacts := serializeRecords(visibleContacts, access)
				response["contacts"] = filterBySelectedItemsWithDefault(contacts, contactsSelectedItems, contactsConfigured)
			}
		}

		// Include site settings in response
		if settings != nil {
			response["hide_login_button"] = settings.HideLoginButton
			response["site_cta_enabled"] = settings.SiteCtaEnabled
			response["footer_cta_enabled"] = settings.FooterCtaEnabled
			response["homepage_custom_content"] = settings.HomepageCustomContent
			response["homepage_section_order"] = settings.HomepageSectionOrder
			response["homepage_sections"] = settings.HomepageSections
			response["skills_category_order"] = settings.SkillsCategoryOrder
		}

		return e.JSON(http.StatusOK, response)
	}))
}
