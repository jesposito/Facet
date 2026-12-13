package hooks

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"facet/services"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func registerPublicFeeds(se *core.ServeEvent, app *pocketbase.PocketBase, purchaseService *services.PurchaseService, rl *services.RateLimitService) {
	// Public posts listing
	// Rate limited: normal tier (60/min)
	// Returns all non-private, non-draft posts for the index page
	se.Router.GET("/api/posts", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {

		settings, err := services.LoadSiteSettings(app)
		if err != nil {
			app.Logger().Warn("Failed to load site settings", "error", err)
		}
		if settings != nil && !settings.HomepageEnabled {
			return e.JSON(http.StatusForbidden, map[string]interface{}{
				"homepage_enabled":     false,
				"landing_page_message": settings.LandingPageMessage,
			})
		}

		// Public, published posts only. Unlisted posts open from their
		// direct link (/api/post/{slug}) but aren't listed, matching
		// the RSS feed and the homepage.
		filter := "visibility = 'public' && is_draft = false"

		postRecords, err := app.FindRecordsByFilter(
			"posts",
			filter,
			"-published_at",
			100,
			0,
			nil,
		)
		if err != nil {
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch posts"})
		}

		posts := serializeRecords(postRecords, newContentAccess(app, purchaseService, e))
		if len(postRecords) > 0 {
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
		}

		// Fetch profile data for page context
		var profile map[string]interface{}
		profileRecords, err := app.FindRecordsByFilter(
			"profile",
			"visibility = 'public'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			p := profileRecords[0]
			profile = map[string]interface{}{
				"id":       p.Id,
				"name":     p.GetString("name"),
				"headline": p.GetString("headline"),
			}
		}

		return e.JSON(http.StatusOK, map[string]interface{}{
			"posts":   posts,
			"profile": profile,
		})
	}))

	// RSS feed for public posts
	se.Router.GET("/rss.xml", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {

		// Fetch profile for channel metadata
		channelTitle := "Facet - Latest Posts"
		channelDescription := "Recent posts"
		profileRecords, err := app.FindRecordsByFilter(
			"profile",
			"visibility != 'private'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			p := profileRecords[0]
			if name := p.GetString("name"); name != "" {
				channelTitle = name + " — Recent Posts"
			}
			if headline := p.GetString("headline"); headline != "" {
				channelDescription = headline
			}
		}

		// Fetch latest public posts
		postRecords, err := app.FindRecordsByFilter(
			"posts",
			"visibility = 'public' && is_draft = false",
			"-published_at",
			50,
			0,
			nil,
		)
		if err != nil {
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch posts"})
		}

		type rssItem struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			GUID        string `xml:"guid"`
			Description string `xml:"description,omitempty"`
			PubDate     string `xml:"pubDate,omitempty"`
		}

		type rssChannel struct {
			Title       string    `xml:"title"`
			Link        string    `xml:"link"`
			Description string    `xml:"description"`
			Items       []rssItem `xml:"item"`
		}

		type rssFeed struct {
			XMLName xml.Name   `xml:"rss"`
			Version string     `xml:"version,attr"`
			Channel rssChannel `xml:"channel"`
		}

		baseURL := strings.TrimSuffix(resolveBaseURL(e), "/")
		items := make([]rssItem, 0, len(postRecords))

		for _, record := range postRecords {
			slug := record.GetString("slug")
			if slug == "" {
				continue
			}

			link := fmt.Sprintf("%s/posts/%s", baseURL, slug)
			pub := record.GetDateTime("published_at")
			pubDate := ""
			if !pub.IsZero() {
				pubDate = pub.Time().UTC().Format(time.RFC1123Z)
			}

			item := rssItem{
				Title:       record.GetString("title"),
				Link:        link,
				GUID:        link,
				Description: record.GetString("excerpt"),
				PubDate:     pubDate,
			}
			items = append(items, item)
		}

		feed := rssFeed{
			Version: "2.0",
			Channel: rssChannel{
				Title:       channelTitle,
				Link:        baseURL,
				Description: channelDescription,
				Items:       items,
			},
		}

		data, err := xml.MarshalIndent(feed, "", "  ")
		if err != nil {
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to render feed"})
		}

		data = append([]byte(xml.Header), data...)
		e.Response.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
		_, _ = e.Response.Write(data)
		return nil
	}))

	// iCal feed for public talks
	se.Router.GET("/talks.ics", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {

		// Fetch profile for calendar metadata
		calendarName := "Facet Talks"
		profileRecords, err := app.FindRecordsByFilter(
			"profile",
			"visibility != 'private'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			p := profileRecords[0]
			if name := p.GetString("name"); name != "" {
				calendarName = name + " — Talks"
			}
		}

		// Fetch public, non-draft talks
		talkRecords, err := app.FindRecordsByFilter(
			"talks",
			"visibility = 'public' && is_draft = false",
			"-date,-sort_order",
			100,
			0,
			nil,
		)
		if err != nil {
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch talks"})
		}

		baseURL := strings.TrimSuffix(resolveBaseURL(e), "/")
		var builder strings.Builder
		builder.WriteString("BEGIN:VCALENDAR\r\n")
		builder.WriteString("VERSION:2.0\r\n")
		builder.WriteString("PRODID:-//Facet//Talks//EN\r\n")
		builder.WriteString("CALSCALE:GREGORIAN\r\n")
		builder.WriteString(fmt.Sprintf("X-WR-CALNAME:%s\r\n", escapeICSText(calendarName)))

		now := time.Now().UTC().Format("20060102T150405Z")
		for _, record := range talkRecords {
			date := record.GetDateTime("date")
			if date.IsZero() {
				continue
			}

			title := record.GetString("title")
			eventName := record.GetString("event")
			location := record.GetString("location")
			desc := record.GetString("description")
			slug := record.GetString("slug")

			url := baseURL
			if slug != "" {
				url = fmt.Sprintf("%s/talks/%s", baseURL, slug)
			} else if record.GetString("event_url") != "" {
				url = record.GetString("event_url")
			}

			// A calendar feed has no buyer, so a paid talk keeps only its
			// public details.
			paid := requiresPurchase(record)

			var descriptionParts []string
			if eventName != "" {
				descriptionParts = append(descriptionParts, fmt.Sprintf("Event: %s", eventName))
			}
			if desc != "" && !paid {
				descriptionParts = append(descriptionParts, desc)
			}
			if record.GetString("event_url") != "" {
				descriptionParts = append(descriptionParts, fmt.Sprintf("Event URL: %s", record.GetString("event_url")))
			}
			if record.GetString("slides_url") != "" && !paid {
				descriptionParts = append(descriptionParts, fmt.Sprintf("Slides: %s", record.GetString("slides_url")))
			}
			if record.GetString("video_url") != "" && !paid {
				descriptionParts = append(descriptionParts, fmt.Sprintf("Video: %s", record.GetString("video_url")))
			}
			description := escapeICSText(strings.Join(descriptionParts, "\\n"))

			builder.WriteString("BEGIN:VEVENT\r\n")
			builder.WriteString(fmt.Sprintf("UID:%s\r\n", escapeICSText(url)))
			builder.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", now))
			builder.WriteString(fmt.Sprintf("DTSTART;VALUE=DATE:%s\r\n", date.Time().UTC().Format("20060102")))
			builder.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", escapeICSText(title)))
			if description != "" {
				builder.WriteString(fmt.Sprintf("DESCRIPTION:%s\r\n", description))
			}
			if location != "" {
				builder.WriteString(fmt.Sprintf("LOCATION:%s\r\n", escapeICSText(location)))
			}
			if url != "" {
				builder.WriteString(fmt.Sprintf("URL:%s\r\n", escapeICSText(url)))
			}
			builder.WriteString("END:VEVENT\r\n")
		}

		builder.WriteString("END:VCALENDAR\r\n")

		e.Response.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		_, _ = e.Response.Write([]byte(builder.String()))
		return nil
	}))

	// Public talks listing
	// Rate limited: normal tier (60/min)
	// Returns all non-private, non-draft talks for the index page
	se.Router.GET("/api/talks", RateLimitMiddleware(rl, "normal")(func(e *core.RequestEvent) error {

		settings, err := services.LoadSiteSettings(app)
		if err != nil {
			app.Logger().Warn("Failed to load site settings", "error", err)
		}
		if settings != nil && !settings.HomepageEnabled {
			return e.JSON(http.StatusForbidden, map[string]interface{}{
				"homepage_enabled":     false,
				"landing_page_message": settings.LandingPageMessage,
			})
		}

		// Public, published talks only. Unlisted talks open from their
		// direct link (/api/talk/{slug}) but aren't listed, matching
		// talks.ics and the homepage.
		filter := "visibility = 'public' && is_draft = false"

		talkRecords, err := app.FindRecordsByFilter(
			"talks",
			filter,
			"-date,-sort_order",
			100,
			0,
			nil,
		)
		if err != nil {
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch talks"})
		}

		talks := serializeRecords(talkRecords, newContentAccess(app, purchaseService, e))

		// Fetch profile data for page context
		var profile map[string]interface{}
		profileRecords, err := app.FindRecordsByFilter(
			"profile",
			"visibility = 'public'",
			"",
			1,
			0,
			nil,
		)
		if err == nil && len(profileRecords) > 0 {
			p := profileRecords[0]
			profile = map[string]interface{}{
				"id":       p.Id,
				"name":     p.GetString("name"),
				"headline": p.GetString("headline"),
			}
		}

		return e.JSON(http.StatusOK, map[string]interface{}{
			"talks":   talks,
			"profile": profile,
		})
	}))
}
