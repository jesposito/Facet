package hooks

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"facet/services"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

var (
	demoModeCache struct {
		sync.RWMutex
		enabled   bool
		checkedAt time.Time
	}
	demoModeCacheTTL = 10 * time.Second
)

func isDemoMode(app core.App) bool {
	demoModeCache.RLock()
	if time.Since(demoModeCache.checkedAt) < demoModeCacheTTL {
		enabled := demoModeCache.enabled
		demoModeCache.RUnlock()
		return enabled
	}
	demoModeCache.RUnlock()

	demoModeCache.Lock()
	defer demoModeCache.Unlock()

	if time.Since(demoModeCache.checkedAt) < demoModeCacheTTL {
		return demoModeCache.enabled
	}

	demoProfile, _ := app.FindFirstRecordByFilter("demo_profile", "")
	demoModeCache.enabled = demoProfile != nil
	demoModeCache.checkedAt = time.Now()
	return demoModeCache.enabled
}

func SetDemoModeCache(enabled bool) {
	demoModeCache.Lock()
	defer demoModeCache.Unlock()
	demoModeCache.enabled = enabled
	demoModeCache.checkedAt = time.Now()
}

func getTableName(app core.App, collection string) string {
	if isDemoMode(app) {
		return "demo_" + collection
	}
	return collection
}

// fetchExternalMedia safely loads external_media records by IDs without relying on expand rules.
func fetchExternalMedia(app core.App, ids []string) ([]map[string]interface{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	filters := make([]string, 0, len(ids))
	params := map[string]interface{}{}
	for i, id := range ids {
		key := fmt.Sprintf("id%d", i)
		filters = append(filters, fmt.Sprintf("id={:%s}", key))
		params[key] = id
	}

	records, err := app.FindRecordsByFilter(
		"external_media",
		strings.Join(filters, " || "),
		"",
		len(ids),
		0,
		params,
	)
	if err != nil {
		return nil, err
	}

	out := make([]map[string]interface{}, 0, len(records))
	for _, r := range records {
		item := map[string]interface{}{
			"id":            r.Id,
			"title":         r.GetString("title"),
			"url":           r.GetString("url"),
			"provider":      r.GetString("provider"),
			"description":   r.GetString("description"),
			"alt_text":      r.GetString("alt_text"),
			"mime":          r.GetString("mime"),
			"thumbnail_url": r.GetString("thumbnail_url"),
		}
		out = append(out, item)
	}

	return out, nil
}

// fetchRelatedRecords loads experience/education records by ID, applying the
// same public + non-draft visibility gating used elsewhere so private/draft
// items are never leaked onto a public project page. Only display fields are
// returned and ordering follows the supplied id list. fieldKeys lists the
// record fields to expose (in addition to id, start_date, end_date).
func fetchRelatedRecords(app core.App, collection string, ids []string, fieldKeys []string) []map[string]interface{} {
	if len(ids) == 0 {
		return nil
	}

	filters := make([]string, 0, len(ids))
	params := map[string]interface{}{}
	for i, id := range ids {
		key := fmt.Sprintf("id%d", i)
		filters = append(filters, fmt.Sprintf("id={:%s}", key))
		params[key] = id
	}

	// Gate to public, non-draft records only (mirrors homepage section filters).
	filter := fmt.Sprintf("(%s) && visibility = 'public' && is_draft = false", strings.Join(filters, " || "))

	records, err := app.FindRecordsByFilter(
		getTableName(app, collection),
		filter,
		"",
		len(ids),
		0,
		params,
	)
	if err != nil {
		return nil
	}

	byID := make(map[string]*core.Record, len(records))
	for _, r := range records {
		byID[r.Id] = r
	}

	out := make([]map[string]interface{}, 0, len(records))
	for _, id := range ids {
		r, ok := byID[id]
		if !ok {
			continue
		}
		item := map[string]interface{}{
			"id":         r.Id,
			"start_date": r.GetString("start_date"),
			"end_date":   r.GetString("end_date"),
		}
		for _, f := range fieldKeys {
			item[f] = r.GetString(f)
		}
		out = append(out, item)
	}

	return out
}

// relationIDs extracts a relation field's id list from a record, handling both
// the []string and []interface{} shapes PocketBase may return.
func relationIDs(record *core.Record, field string) []string {
	switch v := record.Get(field).(type) {
	case []string:
		return v
	case []interface{}:
		ids := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				ids = append(ids, s)
			}
		}
		return ids
	}
	return nil
}

// Reserved slugs that cannot be used for views
// These correspond to existing routes or system paths
// SYNC WITH: frontend/src/params/slug.ts
var ReservedSlugs = map[string]bool{
	// Existing routes
	"admin":    true,
	"api":      true,
	"s":        true,
	"v":        true,
	"projects": true,
	"posts":    true,
	"talks":    true,
	// SvelteKit internal
	"_app": true,
	"_":    true,
	// Static assets
	"assets": true,
	"static": true,
	// Standard web files
	"favicon.ico": true,
	"robots.txt":  true,
	"sitemap.xml": true,
	// System endpoints
	"health":  true,
	"healthz": true,
	"ready":   true,
	// Common reserved paths
	"login":    true,
	"logout":   true,
	"auth":     true,
	"oauth":    true,
	"callback": true,
	// Prevent confusion
	"home":    true,
	"index":   true,
	"default": true,
	"profile": true,
}

// isValidSlug checks if a slug is valid (not reserved and proper format)
func isValidSlug(slug string) bool {
	if slug == "" {
		return false
	}
	// Check reserved
	if ReservedSlugs[strings.ToLower(slug)] {
		return false
	}
	// Check format (alphanumeric, hyphens, underscores, starts with letter/number)
	if len(slug) > 100 {
		return false
	}
	if slug[0] == '_' || slug[0] == '-' {
		return false
	}
	for _, c := range slug {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

type viewRef struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// buildViewMemberships returns a map of itemID -> views that explicitly include that item,
// or that publish it through an all_public section.
// If collectionFilter is provided (non-empty), only that collection is processed.
func buildViewMemberships(app *pocketbase.PocketBase, collectionFilter string) (map[string][]viewRef, error) {
	result := make(map[string][]viewRef)

	// Sorting by id keeps the batches stable, so no view falls between them.
	viewRecords, err := findRecordsInBatches(app, "views", "", "id", nil)
	if err != nil {
		return result, err
	}

	for _, view := range viewRecords {
		sectionsJSON := view.GetString("sections")
		if sectionsJSON == "" {
			continue
		}
		var sections []map[string]interface{}
		if err := json.Unmarshal([]byte(sectionsJSON), &sections); err != nil {
			continue
		}

		for _, section := range sections {
			sectionName, ok := section["section"].(string)
			if !ok {
				continue
			}
			enabled, ok := section["enabled"].(bool)
			if !ok || !enabled {
				continue
			}

			// Handle custom content sections specially
			// For custom sections, the ID is embedded in the section name (e.g., "custom:abc123")
			if isCustomContentSection(sectionName) {
				if collectionFilter != "" && collectionFilter != "custom_content" {
					continue
				}
				customContentId := getCustomContentId(sectionName)
				if customContentId != "" {
					result[customContentId] = append(result[customContentId], viewRef{
						Id:   view.Id,
						Name: view.GetString("name"),
						Slug: view.GetString("slug"),
					})
				}
				continue
			}

			collectionName := getCollectionName(sectionName)
			if collectionName == "" {
				continue
			}
			if collectionFilter != "" && collectionFilter != collectionName {
				continue
			}
			// An all_public section's members are what it publishes today. Picks
			// kept behind the mode aren't on the page, so they don't count.
			if sectionUsesAllPublic(section) {
				records, err := resolveSectionRecords(app, collectionName, sectionName, section, view.Id)
				if err != nil {
					return result, err
				}
				ref := viewRef{Id: view.Id, Name: view.GetString("name"), Slug: view.GetString("slug")}
				for _, record := range records {
					result[record.Id] = append(result[record.Id], ref)
				}
				continue
			}

			items, ok := section["items"].([]interface{})
			// Only map explicit selections; if no items array, the view shows "all" and we skip to avoid marking everything.
			if !ok || len(items) == 0 {
				continue
			}

			for _, raw := range items {
				itemID, ok := raw.(string)
				if !ok || itemID == "" {
					continue
				}
				result[itemID] = append(result[itemID], viewRef{
					Id:   view.Id,
					Name: view.GetString("name"),
					Slug: view.GetString("slug"),
				})
			}
		}
	}

	return result, nil
}

func fileURL(collectionID, recordID, filename string, transform string) string {
	if transform != "" {
		return "/api/files/" + collectionID + "/" + recordID + "/" + filename + "?" + transform
	}
	return "/api/files/" + collectionID + "/" + recordID + "/" + filename
}

// RegisterViewHooks registers view-related API endpoints
func RegisterViewHooks(app *pocketbase.PocketBase, crypto *services.CryptoService, share *services.ShareService, rl *services.RateLimitService) {
	// Register views collection hooks for validation
	registerViewsValidation(app, crypto)
	purchaseService := services.NewPurchaseService(crypto)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		// Get view access info (for frontend to determine access)
		// Rate limited: normal tier (60/min) to prevent enumeration
		se.Router.GET("/api/view/{slug}/access", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
			slug := e.Request.PathValue("slug")

			// Use demo-aware collection name
			viewsCollection := getTableName(app, "views")

			records, err := app.FindRecordsByFilter(
				viewsCollection,
				"slug = {:slug}",
				"",
				1,
				0,
				map[string]interface{}{"slug": slug},
			)

			if err != nil || len(records) == 0 {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "view not found"})
			}

			view := records[0]

			if !view.GetBool("is_active") {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "view not found"})
			}

			visibility := view.GetString("visibility")

			isAuthenticated := isSuperuser(e)
			// Match /data: a private view doesn't exist for visitors, so its
			// ID and name stay hidden too.
			if visibility == "private" && !isAuthenticated {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "view not found"})
			}
			// Metadata follows the same share access rules as the page, without
			// spending a token use. The frontend forwards its visit credentials.
			if visibility == "unlisted" {
				_, denial := checkViewAccess(app, crypto, share, e, view)
				if denial = publicViewDenial(view, denial); denial != nil {
					return e.JSON(denial.status, map[string]string{"error": denial.message})
				}
			}
			return e.JSON(http.StatusOK, map[string]interface{}{
				"view_id":           view.Id,
				"view_name":         view.GetString("name"),
				"slug":              slug,
				"visibility":        visibility,
				"requires_password": visibility == "password" && !isAuthenticated,
				"requires_token":    visibility == "unlisted" && !isAuthenticated,
				"is_authenticated":  isAuthenticated,
			})
		}))

		// Get full view data (with content filtering based on sections config)
		// Rate limited: normal tier (60/min) to prevent scraping
		se.Router.GET("/api/view/{slug}/data", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
			slug := e.Request.PathValue("slug")

			// Check if demo mode is enabled
			isDemoMode := false
			if demoProfile, _ := app.FindFirstRecordByFilter("demo_profile", ""); demoProfile != nil {
				isDemoMode = true
			}

			// Use demo-aware collection name
			viewsCollection := "views"
			if isDemoMode {
				viewsCollection = "demo_views"
			}

			records, err := app.FindRecordsByFilter(
				viewsCollection,
				"slug = {:slug} && is_active = true",
				"",
				1,
				0,
				map[string]interface{}{"slug": slug},
			)

			if err != nil || len(records) == 0 {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "view not found"})
			}

			view := records[0]
			visibility := view.GetString("visibility")
			shouldCountView := !isSuperuser(e)

			tokenRecord, denial := checkViewAccess(app, crypto, share, e, view)
			if denial = publicViewDenial(view, denial); denial != nil {
				return e.JSON(denial.status, map[string]string{"error": denial.message})
			}
			if tokenRecord != nil {
				// Only a token presented on purpose spends a use. Cookies ride along
				// on every same-origin request.
				if explicitShareToken(e) == "" || !consumeShareTokenUse(app, tokenRecord.Id) {
					return e.JSON(http.StatusNotFound, map[string]string{"error": "view not found"})
				}
				issueShareVisitProof(e, crypto, tokenRecord)
			}
			access := newContentAccess(app, purchaseService, e)

			if shouldCountView {
				// Bot-gate and ~30-min dedup the raw view_count so bots and
				// rapid repeat hits from the same visitor don't inflate it.
				// Keyed per-view on the same daily-salted IP hash as access_logs.
				// Internal SSR requests carry the frontend server's IP/UA (the real
				// visitor is not forwarded), so they can't be keyed on the visitor —
				// count those unconditionally, matching pre-change behavior. Direct
				// (non-internal) hits are bot-gated and ~30-min deduped.
				// The Analytics switch covers the raw counter too, not just
				// access_logs. If settings can't be read, don't count.
				if services.IsFeatureEnabled(app, services.FeatureAnalytics, false) &&
					(e.Request.Header.Get("X-Internal") == "true" ||
						services.ShouldCountView(GetUserAgent(e), GetIP(e), view.Id)) {
					// Increment view count and last_viewed_at in the background
					viewID := view.Id
					collection := viewsCollection
					services.SafeGo(app, "view-count-increment", func() {
						record, err := app.FindRecordById(collection, viewID)
						if err != nil {
							return
						}
						record.Set("view_count", record.GetInt("view_count")+1)
						record.Set("last_viewed_at", time.Now())
						if err := app.Save(record); err != nil {
							app.Logger().Warn("Failed to update view metrics", "error", err, "view_id", viewID)
						}
					})
				}
				// access_logs is the analytics source of truth: it has its own
				// bot filter and is intentionally NOT deduped (so unique-visitor
				// counts stay accurate). Logged for every counted request.
				LogViewAccess(app, e, view.Id, slug, "")
			}

			// Build view response
			response := map[string]interface{}{
				"id":         view.Id,
				"slug":       slug,
				"name":       view.GetString("name"),
				"visibility": visibility,
			}

			// Apply overrides if present
			if headline := view.GetString("hero_headline"); headline != "" {
				response["hero_headline"] = headline
			}
			if summary := view.GetString("hero_summary"); summary != "" {
				response["hero_summary"] = summary
			}
			if location := view.GetString("hero_location"); location != "" {
				response["hero_location"] = location
			}
			if ctaText := view.GetString("cta_text"); ctaText != "" {
				response["cta_text"] = ctaText
			}
			if ctaURL := view.GetString("cta_url"); ctaURL != "" {
				response["cta_url"] = ctaURL
			}
			if ctaButtonText := view.GetString("cta_button_text"); ctaButtonText != "" {
				response["cta_button_text"] = ctaButtonText
			}

			// Include cta_enabled (defaults to true if not set, to preserve existing behavior)
			ctaEnabled := true
			if view.Collection().Fields.GetByName("cta_enabled") != nil {
				if view.Get("cta_enabled") != nil {
					ctaEnabled = view.GetBool("cta_enabled")
				}
			}
			response["cta_enabled"] = ctaEnabled

			// Include view-specific accent color (null/empty means inherit from profile)
			if accentColor := view.GetString("accent_color"); accentColor != "" {
				response["accent_color"] = accentColor
			}
			if fontPack := view.GetString("font_pack"); fontPack != "" {
				response["font_pack"] = fontPack
			}
			if heroLayout := view.GetString("hero_layout"); heroLayout != "" {
				response["hero_layout"] = heroLayout
			}
			if heroSpacing := view.GetString("hero_spacing"); heroSpacing != "" {
				response["hero_spacing"] = heroSpacing
			}
			if heroBgColor := view.GetString("hero_bg_color"); heroBgColor != "" {
				response["hero_bg_color"] = heroBgColor
			}

			if heroImage := view.GetString("hero_image"); heroImage != "" {
				response["hero_image_url"] = "/api/files/" + view.Collection().Id + "/" + view.Id + "/" + url.PathEscape(heroImage)
			}

			// Get sections configuration
			sectionsJSON := view.GetString("sections")
			var sections []map[string]interface{}
			if sectionsJSON != "" {
				json.Unmarshal([]byte(sectionsJSON), &sections)
			}

			sectionData := make(map[string]interface{})
			var sectionOrder []string
			sectionLayouts := make(map[string]string)
			sectionWidths := make(map[string]string)
			sectionCategoryOrders := make(map[string][]string)
			sectionDisabledCategories := make(map[string][]string)
			sectionCategoryDisplayModes := make(map[string]map[string]string)
			sectionFeaturedIds := make(map[string]string)

			for _, section := range sections {
				sectionName, ok := section["section"].(string)
				if !ok {
					continue
				}
				enabled, ok := section["enabled"].(bool)
				if !ok || !enabled {
					continue
				}
				// Add to order list
				sectionOrder = append(sectionOrder, sectionName)

				// Extract layout (default to "default" if not specified)
				if layout, ok := section["layout"].(string); ok && layout != "" {
					sectionLayouts[sectionName] = layout
				} else {
					sectionLayouts[sectionName] = getDefaultLayout(sectionName)
				}

				// Extract width (default to "full" if not specified)
				if width, ok := section["width"].(string); ok && width != "" {
					sectionWidths[sectionName] = width
				} else {
					sectionWidths[sectionName] = "full"
				}

				if catOrder, ok := section["categoryOrder"].([]interface{}); ok && len(catOrder) > 0 {
					var categories []string
					for _, cat := range catOrder {
						if catStr, ok := cat.(string); ok {
							categories = append(categories, catStr)
						}
					}
					if len(categories) > 0 {
						sectionCategoryOrders[sectionName] = categories
					}
				}

				// Extract disabledCategories (categories to hide entirely)
				if disabled, ok := section["disabledCategories"].([]interface{}); ok && len(disabled) > 0 {
					var disabledCats []string
					for _, cat := range disabled {
						if catStr, ok := cat.(string); ok {
							disabledCats = append(disabledCats, catStr)
						}
					}
					if len(disabledCats) > 0 {
						sectionDisabledCategories[sectionName] = disabledCats
					}
				}

				// Extract categoryDisplayModes (per-category layout overrides)
				if displayModes, ok := section["categoryDisplayModes"].(map[string]interface{}); ok && len(displayModes) > 0 {
					modes := make(map[string]string)
					for cat, mode := range displayModes {
						if modeStr, ok := mode.(string); ok {
							modes[cat] = modeStr
						}
					}
					if len(modes) > 0 {
						sectionCategoryDisplayModes[sectionName] = modes
					}
				}

				// Extract featuredId (for testimonials featured selection per-view)
				if featuredId, ok := section["featuredId"].(string); ok && featuredId != "" {
					sectionFeaturedIds[sectionName] = featuredId
				}

				// Handle custom content sections specially
				if isCustomContentSection(sectionName) {
					customContentId := getCustomContentId(sectionName)
					if customContentId != "" {
						collectionName := "custom_content"
						if isDemoMode {
							collectionName = "demo_custom_content"
						}
						record, err := app.FindRecordById(collectionName, customContentId)
						if err == nil && isRecordVisibleForSection(record, sectionName, view.Id) {
							itemConfig := make(map[string]map[string]interface{})
							sectionData[sectionName] = serializeRecordsWithOverrides(app, []*core.Record{record}, itemConfig, sectionName, access)
						}
					}
					continue
				}

				collectionName := getCollectionName(sectionName)
				if collectionName == "" {
					continue
				}
				// Use demo collection if demo mode is enabled
				if isDemoMode {
					collectionName = "demo_" + collectionName
				}

				// Extract itemConfig for overrides
				itemConfig := make(map[string]map[string]interface{})
				if itemConfigRaw, ok := section["itemConfig"].(map[string]interface{}); ok {
					for itemID, config := range itemConfigRaw {
						if configMap, ok := config.(map[string]interface{}); ok {
							itemConfig[itemID] = configMap
						}
					}
				}

				// The AI resume reads the same records, so it can't disagree with
				// the page about what this section holds.
				records, err := resolveSectionRecords(app, collectionName, sectionName, section, view.Id)
				if err == nil && len(records) > 0 {
					sectionData[sectionName] = serializeRecordsWithOverrides(app, records, itemConfig, sectionName, access)
				}
			}

			// Fallback to global category order from site settings if not set per-section
			if _, hasSkillsOrder := sectionCategoryOrders["skills"]; !hasSkillsOrder {
				if siteSettings, err := services.LoadSiteSettings(app); err == nil && siteSettings != nil {
					if len(siteSettings.SkillsCategoryOrder) > 0 {
						sectionCategoryOrders["skills"] = siteSettings.SkillsCategoryOrder
					}
				}
			}

			response["sections"] = sectionData
			response["section_order"] = sectionOrder
			response["section_layouts"] = sectionLayouts
			response["section_widths"] = sectionWidths
			response["section_category_orders"] = sectionCategoryOrders
			response["section_disabled_categories"] = sectionDisabledCategories
			response["section_category_display_modes"] = sectionCategoryDisplayModes
			response["section_featured_ids"] = sectionFeaturedIds

			// Add total counts for posts and talks (for "Browse all" link visibility)
			postsTableName := getTableName(app, "posts")
			if postsTotalCount, err := app.CountRecords(postsTableName, dbx.NewExp("visibility = 'public' AND is_draft = false")); err == nil {
				response["posts_total_count"] = postsTotalCount
			}
			talksTableName := getTableName(app, "talks")
			if talksTotalCount, err := app.CountRecords(talksTableName, dbx.NewExp("visibility = 'public' AND is_draft = false")); err == nil {
				response["talks_total_count"] = talksTotalCount
			}

			// Fetch profile data for the view
			profileTableName := "profile"
			if isDemoMode {
				profileTableName = "demo_profile"
			}
			profileRecords, err := app.FindRecordsByFilter(
				profileTableName,
				"visibility != 'private'",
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
			}

			// Include global site CTA enabled setting
			settings, settingsErr := services.LoadSiteSettings(app)
			if settingsErr == nil && settings != nil {
				response["site_cta_enabled"] = settings.SiteCtaEnabled
				response["footer_cta_enabled"] = settings.FooterCtaEnabled
			} else {
				response["site_cta_enabled"] = true   // Default to true
				response["footer_cta_enabled"] = true // Default to true
			}

			return e.JSON(http.StatusOK, response)
		}))

		// Get default view slug/data
		// This endpoint returns the slug of the default view for the homepage
		// Rate limited: normal tier (60/min)
		se.Router.GET("/api/default-view", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
			settings, err := services.LoadSiteSettings(app)
			if err != nil {
				app.Logger().Warn("Failed to load site settings", "error", err)
			}

			if settings != nil && !settings.HomepageEnabled {
				return e.JSON(http.StatusOK, map[string]interface{}{
					"has_default":          false,
					"fallback":             "homepage",
					"homepage_enabled":     false,
					"landing_page_message": settings.LandingPageMessage,
					"hide_login_button":    settings.HideLoginButton,
					"site_cta_enabled":     settings.SiteCtaEnabled,
					"footer_cta_enabled":   settings.FooterCtaEnabled,
				})
			}

			if settings != nil && settings.HomepageEnabled {
				incrementHomepageViewCount(app, e)
			}

			// Find the default view (is_default = true, is_active = true, visibility = public)
			records, err := app.FindRecordsByFilter(
				"views",
				"is_default = true && is_active = true && visibility = 'public'",
				"",
				1,
				0,
				nil,
			)

			if err != nil || len(records) == 0 {
				// Fallback: find the first public active view by creation date
				records, err = app.FindRecordsByFilter(
					"views",
					"is_active = true && visibility = 'public'",
					"created",
					1,
					0,
					nil,
				)
			}

			if err != nil || len(records) == 0 {
				// No default view configured - return indicator
				return e.JSON(http.StatusOK, map[string]interface{}{
					"has_default": false,
					"fallback":    "homepage",
				})
			}

			view := records[0]
			return e.JSON(http.StatusOK, map[string]interface{}{
				"has_default":          true,
				"slug":                 view.GetString("slug"),
				"view_id":              view.Id,
				"name":                 view.GetString("name"),
				"homepage_enabled":     true,
				"landing_page_message": settings.LandingPageMessage,
				"hide_login_button":    settings.HideLoginButton,
				"site_cta_enabled":     settings.SiteCtaEnabled,
				"footer_cta_enabled":   settings.FooterCtaEnabled,
			})
		}))

		// Get site navigation for public pages
		// Returns enabled nav items with resolved view slugs (only public views)
		// Rate limited: normal tier (60/min)
		se.Router.GET("/api/site-nav", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
			settings, err := services.LoadSiteSettings(app)
			if err != nil {
				return e.JSON(http.StatusOK, map[string]interface{}{
					"enabled":  false,
					"mode":     "bar",
					"position": "below",
					"items":    []interface{}{},
				})
			}

			if !settings.SiteNavEnabled || len(settings.SiteNavItems) == 0 {
				return e.JSON(http.StatusOK, map[string]interface{}{
					"enabled":  false,
					"mode":     "bar",
					"position": "below",
					"items":    []interface{}{},
				})
			}

			// Resolve nav items - only include enabled items with public views
			var navItems []map[string]interface{}
			for _, item := range settings.SiteNavItems {
				if !item.Enabled {
					continue
				}

				// Look up the view - must be active and PUBLIC
				view, err := app.FindRecordById("views", item.ViewID)
				if err != nil {
					continue
				}

				if !view.GetBool("is_active") || view.GetString("visibility") != "public" {
					continue
				}

				label := item.Label
				if label == "" {
					label = view.GetString("name")
				}

				navItems = append(navItems, map[string]interface{}{
					"viewId": item.ViewID,
					"slug":   view.GetString("slug"),
					"label":  label,
					"name":   view.GetString("name"),
				})
			}

			return e.JSON(http.StatusOK, map[string]interface{}{
				"enabled":  true,
				"mode":     settings.SiteNavMode,
				"position": settings.SiteNavPosition,
				"items":    navItems,
			})
		}))

		// Admin: view memberships for a collection (which views explicitly include which items)
		se.Router.GET("/api/admin/view-memberships", func(e *core.RequestEvent) error {
			collection := strings.TrimSpace(strings.ToLower(e.Request.URL.Query().Get("collection")))
			memberships, err := buildViewMemberships(app, collection)
			if err != nil {
				app.Logger().Error("failed to build view memberships", "error", err)
				return apis.NewBadRequestError("failed to build view memberships", err)
			}
			return e.JSON(http.StatusOK, map[string]interface{}{
				"memberships": memberships,
			})
		}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

		// Owner only. Grants the private items this Facet selects right now, all
		// or none. The request body is ignored: the saved Facet decides.
		se.Router.POST("/api/view/{id}/private-items", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {
			if err := requireSuperuser(e); err != nil {
				return err
			}
			viewID := e.Request.PathValue("id")
			granted, err := grantSelectedPrivateRecords(app, viewID)
			if errors.Is(err, errGrantViewNotFound) {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "view not found"})
			}
			if err != nil {
				app.Logger().Error("failed to grant private items", "error", err, "view_id", viewID)
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to grant private items"})
			}
			if granted > 0 {
				writeAuditLog(app, "update", "views", viewID, e.Auth.Email(), getIP(e), getUserAgent(e), map[string]any{"private_grants": granted})
			}
			return e.JSON(http.StatusOK, map[string]int{"granted": granted})
		}))

		registerHomepage(se, app, purchaseService, rl)
		registerPublicFeeds(se, app, purchaseService, rl)
		registerProposalActions(se, app)
		registerContentDetails(se, app, crypto, share, purchaseService, rl)

		return se.Next()
	})
}
