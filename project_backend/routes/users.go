package routes

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"project_backend/database"
	"project_backend/models"
	"strings"
	"time"
)

// AddItem handles adding a new item (Lost/Found)

// AddLostItem handles lost item submissions with image uploads
func AddLostItem(w http.ResponseWriter, r *http.Request) {
	// Limit file size
	r.ParseMultipartForm(5 << 20)

	// Get logged-in user from JWT
	loggedInUser, err := ExtractUserID(r)
	if err != nil {
		http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}

	// Parse form data
	itemName := r.FormValue("item_name")
	description := r.FormValue("description")
	placeLost := r.FormValue("place")
	category := r.FormValue("category")

	// Parse date-time
	dateTimeLost, err := time.Parse("2006-01-02 15:04:05", r.FormValue("datetime"))
	if err != nil {
		http.Error(w, "Invalid date format", http.StatusBadRequest)
		return
	}

	// Handle image upload
	file, handler, err := r.FormFile("image_url")
	var imageURL string
	if err == nil {
		defer file.Close()
		os.MkdirAll("uploads", os.ModePerm)
		ext := filepath.Ext(handler.Filename)
		imageName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		imagePath := filepath.Join("uploads", imageName)
		dst, _ := os.Create(imagePath)
		defer dst.Close()
		io.Copy(dst, file)
		imageURL = "/uploads/" + imageName
	}

	// Create lost item struct
	item := models.Item{
		ItemName:    itemName,
		Description: description,
		DateTime:    dateTimeLost,
		Place:       placeLost,
		Category:    category,
		ImageURL:    imageURL,
		UserID:      loggedInUser, // Use JWT user, ignore frontend user_id
	}

	// Insert into database
	_, err = database.DB.Exec(
		"INSERT INTO lost_items (item_name, description, datetime, place, category, image_url, user_id) VALUES (?, ?, ?, ?, ?, ?, ?)",
		item.ItemName, item.Description, item.DateTime, item.Place, item.Category, item.ImageURL, item.UserID,
	)
	if err != nil {
		http.Error(w, "Error adding item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Item added successfully",
		"data":    item,
	})
}

func AddFoundItem(w http.ResponseWriter, r *http.Request) {
	// Same as AddLostItem but insert into found_items
	r.ParseMultipartForm(5 << 20)
	loggedInUser, err := ExtractUserID(r)
	if err != nil {
		http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}

	itemName := r.FormValue("item_name")
	description := r.FormValue("description")
	place := r.FormValue("place")
	category := r.FormValue("category")

	dateTimeFound, err := time.Parse("2006-01-02 15:04:05", r.FormValue("datetime"))
	if err != nil {
		http.Error(w, "Invalid date format", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("image_url")
	var imageURL string
	if err == nil {
		defer file.Close()
		os.MkdirAll("uploads", os.ModePerm)
		ext := filepath.Ext(handler.Filename)
		imageName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		imagePath := filepath.Join("uploads", imageName)
		dst, _ := os.Create(imagePath)
		defer dst.Close()
		io.Copy(dst, file)
		imageURL = "/uploads/" + imageName
	}

	item := models.Item{
		ItemName:    itemName,
		Description: description,
		DateTime:    dateTimeFound,
		Place:       place,
		Category:    category,
		ImageURL:    imageURL,
		UserID:      loggedInUser,
	}

	_, err = database.DB.Exec(
		"INSERT INTO found_items (item_name, description, datetime, place, category, image_url, user_id) VALUES (?, ?, ?, ?, ?, ?, ?)",
		item.ItemName, item.Description, item.DateTime, item.Place, item.Category, item.ImageURL, item.UserID,
	)
	if err != nil {
		http.Error(w, "Error adding item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Item added successfully",
		"data":    item,
	})
}
// GetFeed handles fetching all lost/found items
// Response struct for properly formatted data

func GetLostFeed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := database.DB.Query("SELECT id, item_name, description, datetime, place, category, image_url, user_id FROM lost_items")
	if err != nil {
		http.Error(w, "Error fetching feed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.ItemResponse
	for rows.Next() {
		var item models.Item
		var dateTimeStr string // Scan datetime as a string first

		err := rows.Scan(&item.ID, &item.ItemName, &item.Description, &dateTimeStr, &item.Place, &item.Category, &item.ImageURL, &item.UserID)
		if err != nil {
			http.Error(w, "Error processing feed data: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Convert string to time.Time
		item.DateTime, err = time.Parse("2006-01-02 15:04:05", dateTimeStr)
		if err != nil {
			http.Error(w, "Error parsing datetime: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Convert time.Time to string format for JSON response
		formattedDateTime := item.DateTime.Format("2006-01-02 15:04:05")

		// Ensure the image URL is correctly formatted
		if item.ImageURL == "" {
			item.ImageURL = "http://localhost:8080/uploads/default_image.png" // Provide a default image
		} else if !strings.HasPrefix(item.ImageURL, "http") {
			item.ImageURL = "http://localhost:8080" + item.ImageURL
		}
		// Append to response slice
		items = append(items, models.ItemResponse{
			ID:          item.ID,
			ItemName:    item.ItemName,
			Description: item.Description,
			DateTime:    formattedDateTime, // Return as string
			Place:       item.Place,
			Category:    item.Category,
			ImageURL:    item.ImageURL,
			UserID:      item.UserID,
		})
	}

	// Send JSON response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(items)
}

func GetFoundFeed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := database.DB.Query("SELECT id, item_name, description, datetime, place, category, image_url, user_id, status FROM found_items")
	if err != nil {
		http.Error(w, "Error fetching feed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.ItemResponse

	for rows.Next() {
		var item models.Item
		var dateTimeStr string

		err := rows.Scan(
			&item.ID,
			&item.ItemName,
			&item.Description,
			&dateTimeStr,
			&item.Place,
			&item.Category,
			&item.ImageURL,
			&item.UserID,
			&item.Status,
		)

		if err != nil {
			http.Error(w, "Error processing feed data: "+err.Error(), http.StatusInternalServerError)
			return
		}

		item.DateTime, err = time.Parse("2006-01-02 15:04:05", dateTimeStr)
		if err != nil {
			http.Error(w, "Error parsing datetime: "+err.Error(), http.StatusInternalServerError)
			return
		}

		formattedDateTime := item.DateTime.Format("2006-01-02 15:04:05")

		if item.ImageURL == "" {
			item.ImageURL = "http://localhost:8080/uploads/default_image.png"
		} else if !strings.HasPrefix(item.ImageURL, "http") {
			item.ImageURL = "http://localhost:8080" + item.ImageURL
		}

		items = append(items, models.ItemResponse{
			ID:          item.ID,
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

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(items)
}
func MyListings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract user ID from JWT token
	userID, err := ExtractUserID(r)
	if err != nil {
		http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}

	// Helper function to fetch items from a table
	fetchItems := func(table string) ([]models.ItemResponse, error) {
		query := fmt.Sprintf(
			"SELECT id, item_name, description, datetime, place, category, image_url, user_id FROM %s WHERE user_id = ?",
			table,
		)
		rows, err := database.DB.Query(query, userID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var items []models.ItemResponse
		for rows.Next() {
			var item models.Item
			var dateTimeStr string

			if err := rows.Scan(&item.ID, &item.ItemName, &item.Description, &dateTimeStr,
				&item.Place, &item.Category, &item.ImageURL, &item.UserID); err != nil {
				continue
			}

			item.DateTime, _ = time.Parse("2006-01-02 15:04:05", dateTimeStr)
			formattedDateTime := item.DateTime.Format("2006-01-02 15:04:05")

			// Ensure image URL is complete
			imageURL := item.ImageURL
			if imageURL == "" {
				imageURL = "http://localhost:8080/uploads/default_image.png"
			} else if !strings.HasPrefix(imageURL, "http") {
				imageURL = "http://localhost:8080" + imageURL
			}

			items = append(items, models.ItemResponse{
				ID:          item.ID,
				ItemName:    item.ItemName,
				Description: item.Description,
				DateTime:    formattedDateTime,
				Place:       item.Place,
				Category:    item.Category,
				ImageURL:    imageURL,
				UserID:      item.UserID,
			})
		}
		return items, nil
	}

	// Fetch lost items
	itemsLost, err := fetchItems("lost_items")
	if err != nil {
		http.Error(w, "Error fetching lost items: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Fetch found items
	itemsFound, err := fetchItems("found_items")
	if err != nil {
		http.Error(w, "Error fetching found items: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Send response as JSON
	response := map[string]interface{}{
		"itemsLost":  itemsLost,
		"itemsFound": itemsFound,
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// DeleteLostItem deletes a lost item posted by the logged-in user
// DeleteLostItem deletes a lost item posted by the logged-in user
// DeleteLostItem deletes a lost item posted by the logged-in user using item_name
// DELETE /lost_items/delete
func DeleteLostItem(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    userID, err := ExtractUserID(r)
    if err != nil {
        http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
        return
    }

    var req struct { ItemName string `json:"item_name"` }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ItemName == "" {
        http.Error(w, "Invalid request: item_name is required", http.StatusBadRequest)
        return
    }

    res, err := database.DB.Exec("DELETE FROM lost_items WHERE user_id=? AND item_name=?", userID, req.ItemName)
    if err != nil {
        http.Error(w, "Error deleting lost item: "+err.Error(), http.StatusInternalServerError)
        return
    }

    count, _ := res.RowsAffected()
    if count == 0 {
        http.Error(w, "No lost item found to delete", http.StatusNotFound)
        return
    }

    json.NewEncoder(w).Encode(map[string]string{
        "status":  "success",
        "message": "Lost item deleted successfully",
    })
}

// DELETE /found_items/delete
func DeleteFoundItem(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    userID, err := ExtractUserID(r)
    if err != nil {
        http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
        return
    }

    var req struct { ItemName string `json:"item_name"` }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ItemName == "" {
        http.Error(w, "Invalid request: item_name is required", http.StatusBadRequest)
        return
    }

    res, err := database.DB.Exec("DELETE FROM found_items WHERE user_id=? AND item_name=?", userID, req.ItemName)
    if err != nil {
        http.Error(w, "Error deleting found item: "+err.Error(), http.StatusInternalServerError)
        return
    }

    count, _ := res.RowsAffected()
    if count == 0 {
        http.Error(w, "No found item found to delete", http.StatusNotFound)
        return
    }

    json.NewEncoder(w).Encode(map[string]string{
        "status":  "success",
        "message": "Found item deleted successfully",
    })
}