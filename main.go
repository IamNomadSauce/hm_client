package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hm_client/api"
	"hm_client/model"
	"html/template"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func main() {

	fmt.Println("main")

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/finance", financeHandler)
	http.HandleFunc("/horizon", horizonAcctHandler)
	http.HandleFunc("/add-to-watchlist", addToWatchlistHandler)
	http.HandleFunc("/available-products", availableProductsHandler)
	http.HandleFunc("/trade-entry", tradeEntryHandler)
	http.HandleFunc("/create-trade", newTradeBlockHandler)
	http.HandleFunc("/delete-trade-block", deleteTradeBlockHandler)
	http.HandleFunc("/cancel-order", cancelOrderHandler)
	http.HandleFunc("/positions", positionsHandler)
	http.HandleFunc("/create-trigger", createTriggerHandler)
	http.HandleFunc("/delete-trigger/{id}", deleteTriggerHandler)
	http.HandleFunc("/update-trigger", updateTriggerHandler)
	http.HandleFunc("/alerts", alertsHandler)
	//http.HandleFunc("/change_exchange", exchange_changeHandler)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	err := http.ListenAndServe(":8080", nil)

	// -----------------------------------------------

	// -----------------------------------------------

	err = godotenv.Load()

	url := os.Getenv("URL")

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error retrieval of url", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
	}
	fmt.Println("Test")

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Unexpected status code: %d", resp.StatusCode, string(body))
	}

	fmt.Println("Received Data:", string(body))
}

// renderTemplate executes the given template files and writes the output to the ResponseWriter.
func renderTemplate(w http.ResponseWriter, baseTmpl string, data interface{}, files ...string) {
	// 1. Create a new template with the base name and add the shared function map.
	var funcMap = template.FuncMap{
		"multiply": func(a, b interface{}) float64 {
			var aFloat, bFloat float64

			switch v := a.(type) {
			case int:
				aFloat = float64(v)
			case float64:
				aFloat = v
			default:
				return 0
			}

			switch v := b.(type) {
			case int:
				bFloat = float64(v)
			case float64:
				bFloat = v
			default:
				return 0
			}

			return aFloat * bFloat
		},
		"divide": func(a, b interface{}) float64 {
			var aFloat, bFloat float64

			switch v := a.(type) {
			case int:
				aFloat = float64(v)
			case float64:
				aFloat = v
			default:
				return 0
			}

			switch v := b.(type) {
			case int:
				bFloat = float64(v)
			case float64:
				bFloat = v
			default:
				return 0
			}

			if bFloat == 0 {
				return 0
			}
			return aFloat / bFloat
		},
		"largeArcFlag": largeArcFlag,
		"add":          func(a, b float64) float64 { return a + b },
		"addInt":       func(a, b int) int { return a + b },
		"sub":          func(a, b float64) float64 { return a - b },
		"subInt":       func(a, b int) int { return a - b },
		"mul":          func(a, b float64) float64 { return a * b },
		"div":          func(a, b float64) float64 { return a / b },
		"cos":          math.Cos,
		"sin":          math.Sin,
		"degToRad":     func(deg float64) float64 { return deg * math.Pi / 180 },
		"gt": func(a, b interface{}) bool {
			switch a := a.(type) {
			case int:
				switch b := b.(type) {
				case int:
					return a > b
				case float64:
					return float64(a) > b
				}
			case float64:
				switch b := b.(type) {
				case int:
					return a > float64(b)
				case float64:
					return a > b
				}
			}
			return false // Default case if types are unsupported
		},
		"ge": func(a, b int) bool { return a >= b },
		"le": func(a, b int) bool { return a <= b },
	}

	tmpl, err := template.New(baseTmpl).Funcs(funcMap).ParseFiles(files...)
	if err != nil {
		log.Printf("Error parsing template files: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// 2. Execute the template into a buffer to catch errors before writing to the response.
	//    This prevents partial HTML pages from being sent if an error occurs during execution.
	buf := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(buf, baseTmpl, data)
	if err != nil {
		log.Printf("Error executing template %s: %v", baseTmpl, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// 3. Set the content type and write the buffer to the http.ResponseWriter.
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = buf.WriteTo(w)
	if err != nil {
		log.Printf("Error writing template to response: %v", err)
	}
}

func cancelOrderHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Cancel Order Handler")

	if r.Method != http.MethodPost {
		log.Println("Method Not Allowed")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var request struct {
		OrderID string `json:"order_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.OrderID == "" {
		log.Println("Invalid Order ID")
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	// Construct URL and forward request to backend
	baseURL := os.Getenv("URL")
	url := fmt.Sprintf("%s/cancel-order", baseURL)

	jsonData, err := json.Marshal(request)
	if err != nil {
		log.Printf("Error marshaling payload: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error sending request: %v", err)
		http.Error(w, "Failed to cancel order", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Forward the backend response
	w.Header().Set("Content-Type", "application/json")
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "Failed to cancel order", resp.StatusCode)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Order cancelled successfully",
	})
}

func positionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	baseURL := os.Getenv("URL")
	if baseURL == "" {
		log.Println("positionsHandler: URL env var is empty")
		http.Error(w, "Positions backend is not configured", http.StatusInternalServerError)
		return
	}

	target := baseURL + "/positions"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}

	resp, err := http.Get(target)
	if err != nil {
		log.Printf("positionsHandler: error fetching positions: %v", err)
		http.Error(w, "Failed to fetch positions", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("positionsHandler: error writing response: %v", err)
	}
}

func updateTriggerHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Update Trigger Handler")

	if r.Method != http.MethodPut {
		log.Println("Method Not Allowed")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		TriggerID int                    `json:"trigger_id"`
		Updates   map[string]interface{} `json:"updates"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("REQUEST: %+v", request)

	if request.TriggerID <= 0 {
		log.Println("Invalid Trigger ID")
		http.Error(w, "Invalid trigger ID", http.StatusBadRequest)
		return
	}

	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	baseURL := os.Getenv("URL")
	url := fmt.Sprintf("%s/update-trigger", baseURL) // Construct proper URL

	// Forward the same structure to the backend
	payload := map[string]interface{}{
		"trigger_id": request.TriggerID,
		"updates":    request.Updates,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling payload: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// log.Printf("Trigger:\n%+v", payload)

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error sending request: %v", err)
		http.Error(w, "Failed to update trigger", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Forward the backend response
	w.Header().Set("Content-Type", "application/json")
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "Failed to update trigger", resp.StatusCode)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Trigger updated successfully",
	})
}

func deleteTriggerHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Delete Trigger Handler")

	// Get trigger ID from URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	triggerId, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		http.Error(w, "Invalid trigger ID", http.StatusBadRequest)
		return
	}

	// Only allow DELETE method
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err = godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	url := os.Getenv("URL")

	err = api.DeleteTrigger(url, triggerId)
	if err != nil {
		// log.Printf("Error deleting trigger: %v", err)
		http.Error(w, "Failed to delete trigger", http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Trigger deleted successfully",
	})
}

func alertsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	url := os.Getenv("URL")
	body, err := api.GetAlerts(url)
	if err != nil {
		log.Printf("Error fetching alerts: %v", err)
		http.Error(w, "Failed to fetch alerts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

func createTriggerHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Create Trigger")

	var trigger model.Trigger
	if err := json.NewDecoder(r.Body).Decode(&trigger); err != nil {
		log.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// log.Printf("Creating New Trigger: %+v", trigger)

	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	url := os.Getenv("URL")

	created, err := api.CreateTrigger(url, trigger)
	if err != nil {
		log.Printf("Error creating trigger %v", err)
		http.Error(w, "Failed to create trigger", http.StatusInternalServerError)
		return
	}
	if created.ID == 0 {
		exchanges, listErr := api.GetExchanges(url)
		if listErr != nil {
			log.Printf("CreateTrigger: refetch after missing id failed: %v", listErr)
		} else if match, ok := api.FindCreatedTrigger(exchanges, trigger); ok {
			created = match
		}
	}
	if created.ID == 0 {
		log.Printf("CreateTrigger: still missing id after refetch")
		http.Error(w, "Trigger created but id was not returned", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(created)
}

func newTradeBlockHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Bracket Order Handler")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// log.Printf("Body: %+v", r.Body)

	var TradeGroup model.TradeBlock
	if err := json.NewDecoder(r.Body).Decode(&TradeGroup); err != nil {
		log.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("Creating bracket order: %+v", TradeGroup)

	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	base_url := os.Getenv("URL")
	url := base_url + "/new_trade"

	jsonData, err := json.Marshal(TradeGroup)
	if err != nil {
		log.Printf("Error marshaling request payload: %v", err)
		return
	}
	log.Printf("Sending payload: %s", string(jsonData))

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error sending request: %v", err)
		return
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading response body: %v", err)
		return
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Printf("Unexpected status code: %d, response: %s", resp.StatusCode, string(body))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Bracket order created successfully",
	})
}

func deleteTradeBlockHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Delete Trade Block Handler")

	if r.Method != http.MethodPost {
		log.Println("Method Not Allowed")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		GroupID string `json:"group_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.GroupID == "" {
		log.Println("Invalid Group ID")
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	baseURL := os.Getenv("URL")
	url := fmt.Sprintf("%s/delete-trade-group", baseURL)

	jsonData, err := json.Marshal(request)
	if err != nil {
		log.Printf("Error marshaling payload: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error sending request: %v", err)
		http.Error(w, "Failed to delete trade block", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "Failed to delete trade block", resp.StatusCode)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Trade block deleted successfully",
	})
}

func addToWatchlistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	// Get values from form
	exchangeID, err := strconv.Atoi(r.FormValue("xch_id"))
	if err != nil || exchangeID <= 0 {
		http.Error(w, "Invalid exchange ID", http.StatusBadRequest)
		return
	}
	productID := strings.TrimSpace(r.FormValue("product_id"))
	if productID == "" {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	log.Printf("Frontend handler: exchange_id=%d, product_id=%s", exchangeID, productID)

	// Call the AddToWatchlist function with correct field names
	err = api.AddToWatchlist(os.Getenv("URL"), exchangeID, productID)
	if err != nil {
		log.Printf("Error adding to watchlist: %v", err)
		http.Error(w, "Failed to add to watchlist", http.StatusInternalServerError)
		return
	}

	target := "/finance"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}

	// Redirect back to the finance page
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func availableProductsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	q := r.URL.Query()

	xchID, err := strconv.Atoi(q.Get("xch_id"))
	if err != nil || xchID <= 0 {
		http.Error(w, "Invalid or missing xch_id", http.StatusBadRequest)
		return
	}

	sortBy := q.Get("sort")
	if sortBy == "" {
		sortBy = "volume"
	}

	switch sortBy {
	case "volume", "price", "product_id", "base_name", "status":
	default:
		http.Error(w, "Invalid sort", http.StatusBadRequest)
		return
	}

	dir := q.Get("dir")
	if dir == "" {
		dir = "desc"
	}
	if dir != "asc" && dir != "desc" {
		http.Error(w, "Invalid dir", http.StatusBadRequest)
		return
	}

	limit := 50
	if raw := q.Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}
	}

	offset := 0
	if raw := q.Get("offset"); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil || offset < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
	}
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	result, err := api.GetAvailableProducts(os.Getenv("URL"), xchID, q.Get("q"), sortBy, dir, limit, offset)
	if err != nil {
		log.Printf("Error fetching available products: %v", err)
		http.Error(w, "Failed to fetch available products", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func tradeEntryHandler(w http.ResponseWriter, r *http.Request) {

	log.Println("Trade Entry Handler")

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	entry := r.FormValue("entry")
	stoploss := r.FormValue("stoploss")
	pt1 := r.FormValue("pt1")
	pt2 := r.FormValue("pt2")

	log.Println("Entry:", entry, "StopLoss", stoploss, "PT1", pt1, "PT2", pt2)

	http.Redirect(w, r, "/finance", http.StatusSeeOther)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Home Request")
	renderTemplate(w, "base.html", nil,
		"templates/base.html",
		"templates/home.html",
		"templates/components/navbar.html",
	)
}

func largeArcFlag(angleDiff float64) string {
	if angleDiff > 180 {
		return "1"
	}
	return "0"
}

func financeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Finance Page Request - START")
	start := time.Now()

	// Helper to log phase duration
	phaseStart := start
	logPhase := func(phase string) {
		now := time.Now()
		log.Printf("%s took %v (total: %v)", phase, now.Sub(phaseStart), now.Sub(start))
		phaseStart = now
	}

	// 1. Load .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file:", err)
		// Continue anyway, as env might be set otherwise
	}
	logPhase("godotenv.Load")

	// 2. Get URL from env
	url := os.Getenv("URL")
	if url == "" {
		log.Println("WARNING: URL env var is empty")
	}
	logPhase("os.Getenv(URL)")

	// 3. Fetch exchanges
	exchanges, err := api.GetExchanges(url)
	if err != nil {
		http.Error(w, "Error fetching exchange data: "+err.Error(), http.StatusInternalServerError)
		log.Printf("GetExchanges FAILED after %v: %v", time.Since(start), err)
		return
	}
	logPhase(fmt.Sprintf("GetExchanges (%d exchanges)", len(exchanges)))

	// 4. Parse query parameters
	selectedIndex := 0
	if idxStr := r.URL.Query().Get("selected_index"); idxStr != "" {
		if i, err := strconv.Atoi(idxStr); err == nil && i >= 0 && i < len(exchanges) {
			selectedIndex = i
		}
	}
	selectedExchange := exchanges[selectedIndex]

	// log.Println("Exchange Triggers", selectedExchange.Triggers)

	productIndex := 0
	if idxStr := r.URL.Query().Get("product_index"); idxStr != "" {
		if i, err := strconv.Atoi(idxStr); err == nil && i >= 0 && i < len(selectedExchange.Watchlist) {
			productIndex = i
		}
	}
	selectedProduct := model.Product{}
	if len(selectedExchange.Watchlist) > 0 {
		selectedProduct = selectedExchange.Watchlist[productIndex]
	}

	timeframeIndex := 0
	if idxStr := r.URL.Query().Get("timeframe_index"); idxStr != "" {
		if i, err := strconv.Atoi(idxStr); err == nil && i >= 0 && i < len(selectedExchange.Timeframes) {
			timeframeIndex = i
		}
	}
	selectedTimeframe := model.Timeframe{}
	if len(selectedExchange.Timeframes) > 0 {
		selectedTimeframe = selectedExchange.Timeframes[timeframeIndex]
	}

	candleOffset := 0
	if offsetStr := r.URL.Query().Get("candle_offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			candleOffset = o
		}
	}
	logPhase("Parse query params & select data")

	// 5. Fetch open positions for the selected exchange
	positions, posErr := api.GetPositions(url, selectedExchange.ID)
	if posErr != nil {
		log.Printf("GetPositions FAILED: %v", posErr)
		positions = []model.Position{}
	} else {
		logPhase(fmt.Sprintf("GetPositions (%d positions)", len(positions)))
	}
	var positionsValue, positionsPL float64
	for _, pos := range positions {
		positionsValue += pos.MarketValue
		positionsPL += pos.UnrealizedPL
	}

	// 6. Fetch candles (usually the slowest part)
	var allCandles []model.Candle
	if selectedProduct.ProductID != "" && selectedTimeframe.TF != "" {
		productKey := strings.Replace(selectedProduct.ProductID, "-", "_", -1)
		log.Printf("Fetching candles for %s - %s (exchange: %s)", productKey, selectedTimeframe.TF, selectedExchange.Name)

		allCandles, err = api.GetCandles(productKey, selectedTimeframe.TF, selectedExchange.Name)
		if err != nil {
			log.Printf("GetCandles FAILED after %v: %v", time.Since(phaseStart), err)
		} else {
			logPhase(fmt.Sprintf("GetCandles (%d candles)", len(allCandles)))
		}
	} else {
		log.Println("Skipping candle fetch: missing product ID or timeframe")
		logPhase("GetCandles (skipped)")
	}

	// 7. Prepare display candles
	var displayCandles []model.Candle
	if len(allCandles) > 0 {
		endIndex := len(allCandles) - candleOffset
		if endIndex > 0 {
			displayCandles = allCandles[:endIndex]
		} else {
			displayCandles = allCandles
		}
		if candleOffset >= len(allCandles) && len(allCandles) > 0 {
			candleOffset = len(allCandles) - 1
		}
	}
	logPhase("Prepare displayCandles")

	// 8. Generate trendlines
	var trendlines, trendZilla []model.Trendline
	if len(displayCandles) > 0 {
		trendlines, err = makeAPITrendlines(displayCandles)
		if err != nil {
			log.Printf("makeAPITrendlines error: %v", err)
		} else if len(trendlines) > 0 {
			trendZilla = buildTrendlines(trendlines, 0)
			model.AnnotateTrends(trendZilla, displayCandles)
		}
	}
	logPhase(fmt.Sprintf("Trendline generation (base: %d, final: %d)", len(trendlines), len(trendZilla)))

	// 9. Portfolio total
	var totalValue float64
	for _, asset := range selectedExchange.Portfolio {
		totalValue += asset.Value
	}
	logPhase("Calculate portfolio total")

	// 10. Prepare template data
	data := struct {
		Exchanges          []model.Exchange
		SelectedExchange   model.Exchange
		SelectedIndex      int
		ProductIndex       int
		SelectedProduct    model.Product
		TimeframeIndex     int
		SelectedTimeframe  model.Timeframe
		FilteredTrendlines map[string][]model.Trendline
		BaseTrends         []model.Trendline
		Trendlines         []model.Trendline
		Candles            []model.Candle
		Colors             []string
		TotalValue         float64
		PortfolioData      []PortfolioItem
		Positions          []model.Position
		PositionsValue     float64
		PositionsPL        float64
		CandleOffset       int
		TotalCandleCount   int
	}{
		Exchanges:          exchanges,
		SelectedExchange:   selectedExchange,
		SelectedIndex:      selectedIndex,
		ProductIndex:       productIndex,
		SelectedProduct:    selectedProduct,
		TimeframeIndex:     timeframeIndex,
		SelectedTimeframe:  selectedTimeframe,
		FilteredTrendlines: make(map[string][]model.Trendline),
		BaseTrends:         trendlines,
		Trendlines:         trendZilla,
		Candles:            displayCandles,
		Colors: []string{
			"#3e3e3e", "#82e0aa", "#aeb6bf", "#52be80",
			"#bfc9ca", "#Fe74c3c", "#5499c7", "#34495e",
		},
		TotalValue:       totalValue,
		PortfolioData:    preparePortfolioData(selectedExchange.Portfolio),
		Positions:        positions,
		PositionsValue:   positionsValue,
		PositionsPL:      positionsPL,
		CandleOffset:     candleOffset,
		TotalCandleCount: len(allCandles),
	}
	logPhase("Prepare template data")

	// 11. Render template (can also be slow if large)
	renderTemplate(w, "base.html", data,
		"templates/base.html",
		"templates/finance.html",
		"templates/components/navbar.html",
		"templates/components/chart.html",
	)
	logPhase("renderTemplate")

	// Final total time
	log.Printf("Finance Page Request - COMPLETE (total time: %v)", time.Since(start))
}

// MakeTrendlines generates trendlines based on the given candles.
// func makeTrendlines(candles []model.Candle) ([]model.Trendline, error) {
//
// 	// Return empty slice if no candles are provided
// 	if len(candles) == 0 {
// 		return []model.Trendline{}, nil
// 	}
//
// 	var trendlines []model.Trendline
// 	var current = model.Trendline{}
// 	sliced_candles := candles
//
// 	counter := 0
// 	// startT := time.Now()
//
// 	// Initialize start and end points from the first candle
// 	start := model.Point{
// 		Time:       candles[0].Timestamp,
// 		Point:      candles[0].Low,
// 		TrendStart: candles[0].Close,
// 		Inv:        candles[0].Close,
// 	}
// 	end := model.Point{
// 		Time:       candles[0].Timestamp,
// 		Point:      candles[0].High,
// 		TrendStart: candles[0].Close,
// 		Inv:        candles[0].Close,
// 	}
// 	current = model.Trendline{
// 		Start:     start,
// 		End:       end,
// 		Direction: "up",
// 		Status:    "current",
// 	}
//
// 	for i, candle := range sliced_candles {
// 		// log.Println("Processing candle time: ", candle.Timestamp)
// 		// Condition 1: Higher high in uptrend (continuation)
// 		if candle.High > current.End.Point && current.Direction == "up" {
// 			current.End = model.Point{
// 				Time:       candle.Timestamp,
// 				Point:      candle.High,
// 				Inv:        candle.Low,
// 				TrendStart: math.Max(candle.Close, candle.Open), // (close > open) ? close : open
// 			}
// 			counter = 0
// 		} else if (candle.High > current.End.Inv || (i > 0 && candle.High > candles[i-1].High)) && current.Direction == "down" { // Condition 2: Higher high in downtrend (new uptrend)
// 			counter++
// 			if counter >= 0 { // Confirm reversal after 3 higher highs
// 				current.Status = "done"
// 				trendlines = append(trendlines, current)
// 				current = model.Trendline{
// 					Start: current.End,
// 					End: model.Point{
// 						Time:       candle.Timestamp,
// 						Point:      candle.High,
// 						Inv:        candle.Low,
// 						TrendStart: math.Max(candle.Close, candle.Open),
// 					},
// 					Direction: "up",
// 					Status:    "current",
// 				}
// 				counter = 0
// 			}
// 		} else if (candle.Low < current.End.Inv || (i > 0 && candle.Low < candles[i-1].Low)) && current.Direction == "up" { // Condition 3: Lower low in uptrend (new downtrend)
// 			counter++
// 			if counter >= 0 { // Confirm reversal after 3 lower lows
// 				current.Status = "done"
// 				trendlines = append(trendlines, current)
// 				current = model.Trendline{
// 					Start: current.End,
// 					End: model.Point{
// 						Time:       candle.Timestamp,
// 						Point:      candle.Low,
// 						Inv:        candle.High,
// 						TrendStart: math.Min(candle.Close, candle.Open), // (close > open) ? open : close
// 					},
// 					Direction: "down",
// 					Status:    "current",
// 				}
// 				counter = 0
// 			}
// 		} else if candle.Low < current.End.Point && current.Direction == "down" { // Condition 4: Lower low in downtrend (continuation)
// 			current.End = model.Point{
// 				Time:       candle.Timestamp,
// 				Point:      candle.Low,
// 				Inv:        candle.High,
// 				TrendStart: math.Min(candle.Close, candle.Open),
// 			}
// 			counter = 0
// 		}
// 	}
//
// 	return trendlines, nil
// }

func makeAPITrendlines(candles []model.Candle) ([]model.Trendline, error) {
	if len(candles) == 0 {
		return []model.Trendline{}, nil
	}
	// start_t := time.Now()
	// log.Println("--- makeAPITrendlines Start ---")
	trendlines := []model.Trendline{}
	var current model.Trendline
	sliced_candles := candles
	counter := 0

	// Initialize the first trendline based on the first candle.
	// We start with an "up" trend by default.
	start := model.Point{
		Time:       candles[0].Timestamp,
		Point:      candles[0].Low,
		TrendStart: candles[0].Close,
		Inv:        candles[0].Close,
	}
	end := model.Point{
		Time:       candles[0].Timestamp,
		Point:      candles[0].High,
		TrendStart: candles[0].Close,
		Inv:        candles[0].Close,
	}
	current = model.Trendline{
		Start:     start,
		End:       end,
		Direction: "up",
		Status:    "current",
	}

	for index, candle := range sliced_candles {
		if current.Direction == "up" {
			// Condition 1: A new high is made.
			if candle.High > current.End.Point {
				// --- UPDATED REVERSAL LOGIC ---
				// Check for reversal: new high, new lower low, AND it's a red candle (Close < Open).
				if candle.Low < current.End.Inv && candle.Close < candle.Open {
					// log.Printf("  [Reversal] UP->DOWN reversal on red candle at index %d. High: %.2f, Low: %.2f", index, candle.High, candle.Low)

					// 1. Finalize the current uptrend at the new high.
					current.End = model.Point{
						Time:       candle.Timestamp,
						Point:      candle.High,
						Inv:        candle.Low,
						TrendStart: math.Max(candle.Close, candle.Open),
					}
					current.Status = "done"
					// current.Color = "gray"
					trendlines = append(trendlines, current)

					// 2. Start a new downtrend from the high.
					current = model.Trendline{
						Start: current.End, // Starts from the high of the reversal candle
						End: model.Point{
							Time:       candle.Timestamp,
							Point:      candle.Low,
							Inv:        candle.High,
							TrendStart: math.Min(candle.Close, candle.Open),
						},
						// Color:     "green",
						Direction: "down",
						Status:    "current",
					}
					counter = 0
					continue // Skip to the next candle
				}

				// Original logic: If it's just a new high or not a valid reversal, extend the current uptrend.
				current.End = model.Point{
					Time:       candle.Timestamp,
					Point:      candle.High,
					Inv:        candle.Low,
					TrendStart: math.Max(candle.Close, candle.Open),
				}
				counter = 0
				// Condition 2: The trend is invalidated by a new low without a new high.
			} else if candle.Low < current.End.Inv || (index > 0 && candle.Low < candles[index-1].Low) {
				counter++
				if counter >= 1 {
					// Finalize the uptrend and start a new downtrend.
					current.Status = "done"
					trendlines = append(trendlines, current)
					current = model.Trendline{
						Start: current.End,
						End: model.Point{
							Time:       candle.Timestamp,
							Point:      candle.Low,
							Inv:        candle.High,
							TrendStart: math.Min(candle.Close, candle.Open),
						},
						// Color:     "red",
						Direction: "down",
						Status:    "current",
					}
					// log.Printf("  [Trend] Starting DOWN trend at index %d, end point %.2f", index, current.End.Point)
					counter = 0
				}
			}
		} else if current.Direction == "down" {
			// Condition 1: A new low is made.
			if candle.Low < current.End.Point {
				// --- UPDATED REVERSAL LOGIC ---
				// Check for reversal: new low, new higher high, AND it's a green candle (Close > Open).
				if candle.High > current.End.Inv && candle.Close > candle.Open {
					// log.Printf("  [Reversal] DOWN->UP reversal on green candle at index %d. Low: %.2f, High: %.2f", index, candle.Low, candle.High)

					// 1. Finalize the current downtrend at the new low.
					current.End = model.Point{
						Time:       candle.Timestamp,
						Point:      candle.Low,
						Inv:        candle.High,
						TrendStart: math.Min(candle.Close, candle.Open),
					}
					current.Status = "done"
					trendlines = append(trendlines, current)

					// 2. Start a new uptrend from the low.
					current = model.Trendline{
						Start: current.End, // Starts from the low of the reversal candle
						End: model.Point{
							Time:       candle.Timestamp,
							Point:      candle.High,
							Inv:        candle.Low,
							TrendStart: math.Max(candle.Close, candle.Open),
						},
						// Color:     "green",
						Direction: "up",
						Status:    "current",
					}
					counter = 0
					continue // Skip to the next candle
				}
				// --- END UPDATED LOGIC ---

				// Original logic: If it's just a new low or not a valid reversal, extend the current downtrend.
				current.End = model.Point{
					Time:       candle.Timestamp,
					Point:      candle.Low,
					Inv:        candle.High,
					TrendStart: math.Min(candle.Close, candle.Open),
				}
				counter = 0
				// Condition 2: The trend is invalidated by a new high without a new low.
			} else if candle.High > current.End.Inv || (index > 0 && candle.High > candles[index-1].High) {
				counter++
				if counter >= 1 {
					// Finalize the downtrend and start a new uptrend.
					current.Status = "done"
					// log.Printf("  [Trend] Finalizing DOWN trend at index %d, end point %.2f", index, current.End.Point)
					trendlines = append(trendlines, current)
					current = model.Trendline{
						Start: current.End,
						End: model.Point{
							Time:       candle.Timestamp,
							Point:      candle.High,
							Inv:        candle.Low,
							TrendStart: math.Max(candle.Close, candle.Open),
						},
						// Color:     "green",
						Direction: "up",
						Status:    "current",
					}
					// log.Printf("  [Trend] Starting UP trend at index %d, end point %.2f", index, current.End.Point)
					counter = 0
				}
			}
		}
	}
	// Add the final "current" trendline to the results.
	trendlines = append(trendlines, current)
	// log.Printf("--- makeAPITrendlines End --- Returning %d trends.", len(trendlines))
	// end_t := time.Now()
	// log.Println("Total time computing trendlines:", end_t.Sub(start_t))
	return trendlines, nil
}

var totalTrends = 0

func buildTrendlines(trendlines []model.Trendline, depth int) []model.Trendline {
	const minCount = 1 // or 5 — your choice, now safe
	const maxDepth = 32
	if len(trendlines) <= minCount || depth >= maxDepth {
		log.Println("Build Trends Complete at depth", depth, len(trendlines))
		return trendlines
	}

	dx_trends, err := dxTrendlines(trendlines)
	if err != nil || len(dx_trends) == 0 {
		return trendlines
	}
	if len(dx_trends) >= len(trendlines) {
		log.Println("Build Trends stalled at depth", depth, len(trendlines))
		return trendlines
	}

	// dxTrendlines appends the active swing last. Every level's output becomes
	// the next level's children, so this marks the whole current path.
	for i := range dx_trends {
		dx_trends[i].Status = "contained"
	}
	dx_trends[len(dx_trends)-1].Status = "current"

	for i := range dx_trends {
		v := &dx_trends[i]

		startIdx := sort.Search(len(trendlines), func(k int) bool {
			return trendlines[k].Start.Time >= v.Start.Time
		})
		endIdx := len(trendlines)
		if i+1 < len(dx_trends) {
			nextStart := dx_trends[i+1].Start.Time
			endIdx = sort.Search(len(trendlines), func(k int) bool {
				return trendlines[k].Start.Time >= nextStart
			})
		}

		v.Color = v.End.Color
		v.TrendLines = unwrapIdentityChildren(model.Trendline{
			Start:      v.Start,
			End:        v.End,
			Color:      v.Color,
			TrendLines: trendlines[startIdx:endIdx],
		})
	}

	return buildTrendlines(dx_trends, depth+1)
}

func sameSpan(a, b model.Trendline) bool {
	return a.Start.Time == b.Start.Time && a.End.Time == b.End.Time &&
		a.Start.Point == b.Start.Point && a.End.Point == b.End.Point
}

func unwrapIdentityChildren(parent model.Trendline) []model.Trendline {
	out := make([]model.Trendline, 0, len(parent.TrendLines))

	var walk func([]model.Trendline)
	walk = func(kids []model.Trendline) {
		for _, kid := range kids {
			if sameSpan(parent, kid) {
				walk(kid.TrendLines)
				continue
			}
			out = append(out, kid)
		}
	}

	walk(parent.TrendLines)
	return out
}

func dxTrendlines(trendlines []model.Trendline) ([]model.Trendline, error) {

	windowedTrends := windowArray(trendlines, 3)

	// Iterate over the windowed trendlines to assign labels and colors
	for i, window := range windowedTrends {
		if len(window) == 3 {
			a, b, c := window[0], window[1], window[2]

			// Determine the label and color based on the trend
			if c.End.Point < b.End.Point && c.End.Point > a.End.Point {
				c.End.Label = "HL"
				c.End.Color = "cyan"
				c.Color = "cyan"
			} else if c.End.Point < a.End.Point && b.End.Point > a.End.Point {
				c.End.Label = "LL"
				c.End.Color = "red"
				c.Color = "red"
			} else if c.End.Point > b.End.Point && c.End.Point > a.End.Point {
				c.End.Label = "HH"
				c.End.Color = "green"
				c.Color = "green"
			} else if c.End.Point < a.End.Point && b.End.Point < c.End.Point {
				c.End.Label = "LH"
				c.End.Color = "orange"
				c.Color = "orange"
			}
			fmt.Printf("%s", c.Label)

			//fmt.Printf("Trendline: %v %v\n", c.End.Time, c.Label)

			// Update the trendlines with the new labels and colors
			trendlines[i+2].End.Label = c.End.Label
			trendlines[i+2].End.Color = c.End.Color
		}
	}

	if len(trendlines) == 0 {
		return nil, nil
	}
	current, direction := model.SeedL2(trendlines[0])
	return_trends := []model.Trendline{}

	for _, trend := range trendlines {
		var closed *model.Trendline
		direction, closed = model.ApplyL2Swing(&current, trend, direction)
		if closed != nil {
			return_trends = append(return_trends, *closed)
		}
	}

	return_trends = append(return_trends, current)

	// log.Printf("Trendlines %+v", len(return_trends))

	return return_trends, nil
}

func windowArray(trends []model.Trendline, windowSize int) [][]model.Trendline {
	var windowedTrends [][]model.Trendline
	for i := 0; i < len(trends); i++ {
		var window []model.Trendline
		for j := i; j < i+windowSize && j < len(trends); j++ {
			window = append(window, trends[j])
		}
		if len(window) == windowSize {
			windowedTrends = append(windowedTrends, window)
		}
	}
	return windowedTrends
}

type PortfolioItem struct {
	Asset      string  `json:"asset"`
	Value      float64 `json:"value"`
	Color      string  `json:"color"`
	Percentage float64 `json:"percentage"`
	StartAngle float64
	EndAngle   float64
}

func preparePortfolioData(portfolio []model.Asset) []PortfolioItem {
	var total float64
	for _, asset := range portfolio {
		holdValue, _ := strconv.ParseFloat(asset.Hold.Value, 64)
		total += asset.Value + holdValue
	}

	colors := []string{
		"#3e3e3e", "#82e0aa", "#aeb6bf", "#52be80",
		"#bfc9ca", "#Fe74c3c", "#5499c7", "#34495e",
	}

	var items []PortfolioItem
	cumulativePercentage := 0.0
	for i, asset := range portfolio {
		holdValue, _ := strconv.ParseFloat(asset.Hold.Value, 64)
		totalAssetValue := asset.Value + holdValue
		percentage := (totalAssetValue / total) * 100

		startAngle := (cumulativePercentage / 100) * 360
		cumulativePercentage += percentage
		endAngle := (cumulativePercentage / 100) * 360

		item := PortfolioItem{
			Asset:      asset.Asset,
			Value:      totalAssetValue,
			Color:      colors[i%len(colors)],
			Percentage: percentage,
			StartAngle: startAngle,
			EndAngle:   endAngle,
		}

		items = append(items, item)
		log.Println(item.Asset, item.Percentage, item.StartAngle, item.EndAngle)
	}

	return items
}

func horizonAcctHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Horizon Account")
	err := godotenv.Load()

	acctID := os.Getenv("HORIZON_ID")
	if acctID == "" {
		log.Println("Horizon_id not set in .env file")
		http.Error(w, "Horizon Account ID is not configured", http.StatusInternalServerError)
		return
	}

	account, err := api.GetAccountDetails(acctID)
	if err != nil {
		log.Printf("Error getting account details: %v", err)
	}

	trades, err := api.GetTrades(acctID)
	if err != nil {
		log.Printf("Error getting trades: %v", err)
	}

	offers, err := api.GetOffers(acctID)
	if err != nil {
		log.Printf("Error getting offers: %v", err)
	}

	payments, err := api.GetPayments(acctID)
	if err != nil {
		log.Printf("Error getting payments: %v", err)
	}

	data := struct {
		Account  model.HorizonAccount
		Trades   model.HorizonTradeResponse
		Offers   model.HorizonOfferResponse
		Payments model.HorizonPaymentResponse
	}{
		Account:  account,
		Trades:   trades,
		Offers:   offers,
		Payments: payments,
	}

	renderTemplate(w, "base.html", data,
		"templates/base.html",
		"templates/horizon.html",
		"templates/components/navbar.html",
	)
}
