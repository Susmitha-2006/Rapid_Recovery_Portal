package routes

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"project_backend/models"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"project_backend/database"
)

// HandleMoveToReturned moves an item from lost_items to returned_items

// LostMoveToReturned moves a lost item to the returned items table
// LostMoveToReturned moves a lost item to the returned items table
func LostMoveToReturned(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get lost item ID from URL path
	vars := mux.Vars(r)
	lostItemID, err := strconv.Atoi(vars["id"])
	if err != nil {
		log.Println("Invalid lost item ID:", err)
		http.Error(w, `{"error": "Invalid lost item ID"}`, http.StatusBadRequest)
		return
	}

	// Parse found_item_id from request body
	var requestBody struct {
		FoundItemID int `json:"found_item_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		log.Println("Failed to decode request body:", err)
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := database.DB.Begin()
	if err != nil {
		log.Println("Failed to start transaction:", err)
		http.Error(w, `{"error": "Failed to start transaction"}`, http.StatusInternalServerError)
		return
	}

	// Insert lost item into returned_items with status "Returned"
	query := `
		INSERT INTO returned_items (item_name, description, place, category, datetime, user_id, image_url, status)
		SELECT item_name, description, place, category, datetime, user_id, COALESCE(image_url, ''), 'Returned'
		FROM lost_items WHERE id = ?`
	_, err = tx.Exec(query, lostItemID)
	if err != nil {
		tx.Rollback()
		log.Println("Failed to insert into returned_items:", err)
		http.Error(w, `{"error": "Failed to move lost item"}`, http.StatusInternalServerError)
		return
	}

	// Delete lost item from lost_items
	_, err = tx.Exec("DELETE FROM lost_items WHERE id = ?", lostItemID)
	if err != nil {
		tx.Rollback()
		log.Println("Failed to delete lost item:", err)
		http.Error(w, `{"error": "Failed to delete lost item"}`, http.StatusInternalServerError)
		return
	}

	// Delete found item from found_items
	_, err = tx.Exec("DELETE FROM found_items WHERE id = ?", requestBody.FoundItemID)
	if err != nil {
		tx.Rollback()
		log.Println("Failed to delete found item:", err)
		http.Error(w, `{"error": "Failed to delete found item"}`, http.StatusInternalServerError)
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Println("Failed to commit transaction:", err)
		http.Error(w, `{"error": "Failed to commit transaction"}`, http.StatusInternalServerError)
		return
	}

	// Respond success
	response := map[string]string{
		"message": fmt.Sprintf("Lost item %d marked as returned and found item %d deleted", lostItemID, requestBody.FoundItemID),
	}
	json.NewEncoder(w).Encode(response)
}

// ReturnedFeed - Fetches all returned items

func ReturnedFeed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Query to get returned items including status
	rows, err := database.DB.Query(`
		SELECT item_name, description, datetime, place, category, image_url, user_id, status 
		FROM returned_items
	`)
	if err != nil {
		log.Println("Database query error:", err)
		http.Error(w, "Error fetching feed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.ItemResponse

	for rows.Next() {
		var item models.Item
		var dateTimeStr string

		// Scan all columns including status
		if err := rows.Scan(&item.ItemName, &item.Description, &dateTimeStr, &item.Place, &item.Category, &item.ImageURL, &item.UserID, &item.Status); err != nil {
			log.Println("Error scanning row:", err)
			http.Error(w, "Error processing feed data", http.StatusInternalServerError)
			return
		}

		// Handle datetime parsing
		formattedDateTime := "Unknown"
		if dateTimeStr != "" {
			if parsedTime, err := time.Parse("2006-01-02 15:04:05", dateTimeStr); err == nil {
				formattedDateTime = parsedTime.Format("2006-01-02 15:04:05")
			} else {
				log.Println("Datetime parsing error:", err)
			}
		}

		// Ensure image URL is properly formatted
		if item.ImageURL == "" {
			item.ImageURL = "http://localhost:8080/uploads/default_image.png"
		} else if !strings.HasPrefix(item.ImageURL, "http") {
			item.ImageURL = "http://localhost:8080" + item.ImageURL
		}

		// Append processed item to response slice including status
		items = append(items, models.ItemResponse{
			ItemName:    item.ItemName,
			Description: item.Description,
			DateTime:    formattedDateTime,
			Place:       item.Place,
			Category:    item.Category,
			ImageURL:    item.ImageURL,
			UserID:      item.UserID,
			Status:      item.Status,
		})
	}

	// Send JSON response
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(items); err != nil {
		log.Println("Error encoding JSON response:", err)
		http.Error(w, "Error sending response", http.StatusInternalServerError)
	}
}
func VerifyFoundItem(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")

	_, err := database.DB.Exec(
		"UPDATE found_items SET status='Received' WHERE id=?",
		id,
	)

	if err != nil {
		http.Error(w, "Error updating item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Item marked as received",
	})
}
