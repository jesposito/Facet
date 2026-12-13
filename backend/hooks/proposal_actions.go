package hooks

import (
	"encoding/json"
	"net/http"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

func registerProposalActions(se *core.ServeEvent, app *pocketbase.PocketBase) {
	// Apply import proposal
	se.Router.POST("/api/proposals/{id}/apply", func(e *core.RequestEvent) error {
		if e.Auth == nil {
			return e.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		}

		proposalID := e.Request.PathValue("id")
		proposal, err := app.FindRecordById("import_proposals", proposalID)
		if err != nil {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "proposal not found"})
		}

		if proposal.GetString("status") != "pending" {
			return e.JSON(http.StatusBadRequest, map[string]string{"error": "proposal already processed"})
		}

		var req struct {
			AppliedFields map[string]bool        `json:"applied_fields"` // field -> should apply
			LockedFields  []string               `json:"locked_fields"`  // fields to lock
			Edits         map[string]interface{} `json:"edits"`          // manual edits
		}

		if err := e.BindBody(&req); err != nil {
			return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
		}

		// Get proposed data
		var proposedData map[string]interface{}
		if err := json.Unmarshal([]byte(proposal.GetString("proposed_data")), &proposedData); err != nil {
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "invalid proposal data"})
		}

		// Apply edits
		for field, value := range req.Edits {
			proposedData[field] = value
		}

		// Get or create project
		projectID := proposal.GetString("project_id")
		var project *core.Record

		if projectID != "" {
			project, err = app.FindRecordById("projects", projectID)
			if err != nil {
				return e.JSON(http.StatusNotFound, map[string]string{"error": "project not found"})
			}
		} else {
			collection, err := app.FindCollectionByNameOrId("projects")
			if err != nil {
				return e.JSON(http.StatusInternalServerError, map[string]string{"error": "projects collection not found"})
			}
			project = core.NewRecord(collection)
		}

		// Get existing field locks
		var fieldLocks map[string]bool
		existingLocks := project.GetString("field_locks")
		if existingLocks != "" {
			json.Unmarshal([]byte(existingLocks), &fieldLocks)
		}
		if fieldLocks == nil {
			fieldLocks = make(map[string]bool)
		}

		// Apply fields that are approved and not locked
		for field, shouldApply := range req.AppliedFields {
			if shouldApply && !fieldLocks[field] {
				if value, exists := proposedData[field]; exists {
					project.Set(field, value)
				}
			}
		}

		// Update field locks
		for _, field := range req.LockedFields {
			fieldLocks[field] = true
		}
		fieldLocksJSON, _ := json.Marshal(fieldLocks)
		project.Set("field_locks", string(fieldLocksJSON))

		// Link to source
		sourceID := proposal.GetString("source_id")
		if sourceID != "" {
			project.Set("source_id", sourceID)
		}

		if err := app.Save(project); err != nil {
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save project"})
		}

		// Update source with project link
		if sourceID != "" {
			source, _ := app.FindRecordById("sources", sourceID)
			if source != nil {
				source.Set("project_id", project.Id)
				source.Set("sync_status", "success")
				app.Save(source)
			}
		}

		// Mark proposal as applied
		appliedJSON, _ := json.Marshal(req.AppliedFields)
		proposal.Set("status", "applied")
		proposal.Set("applied_fields", string(appliedJSON))
		app.Save(proposal)

		return e.JSON(http.StatusOK, map[string]interface{}{
			"project_id": project.Id,
			"status":     "applied",
		})
	}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))

	// Reject import proposal
	se.Router.POST("/api/proposals/{id}/reject", func(e *core.RequestEvent) error {
		if e.Auth == nil {
			return e.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		}

		proposalID := e.Request.PathValue("id")
		proposal, err := app.FindRecordById("import_proposals", proposalID)
		if err != nil {
			return e.JSON(http.StatusNotFound, map[string]string{"error": "proposal not found"})
		}

		proposal.Set("status", "rejected")
		app.Save(proposal)

		return e.JSON(http.StatusOK, map[string]string{"status": "rejected"})
	}).Bind(apis.RequireAuth("users", core.CollectionNameSuperusers))
}
