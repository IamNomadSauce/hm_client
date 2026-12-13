package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hm_client/model"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"
	"strconv"

	"github.com/joho/godotenv"
)

func GetExchanges(url string) ([]model.Exchange, error) {
	fmt.Println("\n------------------------------------\n API:GetExchanges \n------------------------------------\n ")
	start_t := time.Now()
	url = url + "/exchanges"
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("Error retrieving URL: %v", err)
	}

	defer resp.Body.Close()

	raw_exchanges, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Status Code: %d, raw_exchanges: %s", resp.StatusCode, string(raw_exchanges))
	}

	var exchanges []model.Exchange
	err = json.Unmarshal(raw_exchanges, &exchanges)
	if err != nil {
		log.Printf("Error unmarshalling Exchanges %v", err)
		return nil, err
	}

	for exchange := range exchanges {
		fmt.Println("\n----------------------------\n")
		fmt.Println(exchanges[exchange].Name)
		// fmt.Println(exchanges[exchange].Watchlist)
		// fmt.Println(exchanges[exchange].Timeframes)
		// fmt.Println("Available Products", exchanges[exchange].AvailableProducts)
		portfolio := exchanges[exchange].Portfolio
		for _, asset := range portfolio {
			fmt.Println(asset.Asset)
			fmt.Println(asset.Value)
		}
		// for _, order := range exchanges[exchange].Orders {
		// 	log.Printf("GET_EXCHANGES_ORDER: %+v", order)
		// }
		fmt.Println("\n----------------------------\n")
	}
	// end_t := time.Now()
	// log.Println("Pre-loop time delta", end_t.Sub(start_t))

	// for exchange := range exchanges {
	// 	fmt.Println("\n----------------------------\n")
	// 	fmt.Println(exchanges[exchange].Name)
	// 	// fmt.Println(exchanges[exchange].Watchlist)
	// 	// fmt.Println(exchanges[exchange].Timeframes)
	// 	// fmt.Println("Available Products", exchanges[exchange].AvailableProducts)
	// 	portfolio := exchanges[exchange].Portfolio
	// 	for _, asset := range portfolio {
	// 		fmt.Println(asset.Asset)
	// 		fmt.Println(asset.Value)
	// 	}
	// 	fmt.Println("\n----------------------------\n")
	// }
	// fmt.Println("Exchanges", exchanges)
	end_t := time.Now()
	log.Println("Post-loop time delta", end_t.Sub(start_t))

	return exchanges, nil
}

func GetPositions(baseURL string, xchID int) ([]model.Position, error) {
	log.Printf("API:GetPositions xch_id=%d", xchID)
	requestURL := baseURL + "/positions"
	if xchID > 0 {
		requestURL += "?xch_id=" + strconv.Itoa(xchID)
	}

	resp, err := http.Get(requestURL)
	if err != nil {
		return nil, fmt.Errorf("Error retrieving positions: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading positions response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Status Code: %d, body: %s", resp.StatusCode, string(body))
	}

	var positions []model.Position
	if err := json.Unmarshal(body, &positions); err != nil {
		return nil, fmt.Errorf("Error unmarshalling positions: %v", err)
	}
	if positions == nil {
		positions = []model.Position{}
	}
	return positions, nil
}

func CreateTrigger(baseURL string, trigger model.Trigger) (model.Trigger, error) {
	log.Printf("API:CreateTrigger\n%+v", trigger)
	url := baseURL + "/create-trigger"
	jsonData, err := json.Marshal(trigger)
	if err != nil {
		return model.Trigger{}, fmt.Errorf("Error marshaling request payload: %v", err)
	}
	log.Printf("Sending payload: %s", string(jsonData))
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return model.Trigger{}, fmt.Errorf("Error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return model.Trigger{}, fmt.Errorf("Error sending request: %v", err)
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return model.Trigger{}, fmt.Errorf("Error reading response body: %v", err)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return model.Trigger{}, fmt.Errorf("Unexpected status Code: %d, response: %s", resp.StatusCode, string(body))
	}
	log.Printf("CreateTrigger response: %s", string(body))
	if created, ok := parseCreatedTrigger(body, trigger); ok {
		return created, nil
	}
	log.Printf("CreateTrigger: response had no id: %s", string(body))
	return trigger, nil
}

func parseCreatedTrigger(body []byte, fallback model.Trigger) (model.Trigger, bool) {
	var created model.Trigger
	if err := json.Unmarshal(body, &created); err == nil && created.ID != 0 {
		return created, true
	}
	var wrapper struct {
		ID      int            `json:"id"`
		Trigger *model.Trigger `json:"trigger"`
		Data    *model.Trigger `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapper); err == nil {
		if wrapper.Trigger != nil && wrapper.Trigger.ID != 0 {
			return *wrapper.Trigger, true
		}
		if wrapper.Data != nil && wrapper.Data.ID != 0 {
			return *wrapper.Data, true
		}
		if wrapper.ID != 0 {
			fallback.ID = wrapper.ID
			return fallback, true
		}
	}
	var alt map[string]interface{}
	if err := json.Unmarshal(body, &alt); err == nil {
		if id := extractTriggerID(alt); id != 0 {
			fallback.ID = id
			return fallback, true
		}
	}
	return fallback, false
}

func extractTriggerID(m map[string]interface{}) int {
	keys := []string{"id", "ID", "trigger_id", "TriggerID", "triggerId"}
	for _, key := range keys {
		if id, ok := asInt(m[key]); ok && id != 0 {
			return id
		}
	}
	for _, nestedKey := range []string{"trigger", "data", "result"} {
		nested, ok := m[nestedKey].(map[string]interface{})
		if !ok {
			continue
		}
		if id := extractTriggerID(nested); id != 0 {
			return id
		}
	}
	return 0
}

func asInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			return 0, false
		}
		return int(i), true
	case string:
		var i int
		if _, err := fmt.Sscanf(n, "%d", &i); err == nil {
			return i, true
		}
	}
	return 0, false
}

func FindCreatedTrigger(exchanges []model.Exchange, want model.Trigger) (model.Trigger, bool) {
	var best model.Trigger
	found := false
	for _, ex := range exchanges {
		if want.XchID != 0 && ex.ID != want.XchID {
			continue
		}
		for _, t := range ex.Triggers {
			if t.ProductID != want.ProductID || t.Type != want.Type {
				continue
			}
			if want.Price != 0 && abs(t.Price-want.Price) > 1e-8 {
				continue
			}
			if !found || t.ID > best.ID {
				best = t
				found = true
			}
		}
	}
	return best, found
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// func CreateTrigger(baseURL string, trigger model.Trigger) error {
// 	log.Printf("API:CreateTrigger\n%+v", trigger)
// 	url := baseURL + "/create-trigger"
//
// 	jsonData, err := json.Marshal(trigger)
// 	if err != nil {
// 		return fmt.Errorf("Error marshaling request payload: %v", err)
// 	}
// 	log.Printf("Sending payload: %s", string(jsonData))
//
// 	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return fmt.Errorf("Error creating request: %v", err)
// 	}
//
// 	req.Header.Set("Content-Type", "application/json")
//
// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return fmt.Errorf("Error sending request: %v", err)
// 	}
// 	defer resp.Body.Close()
//
// 	body, err := ioutil.ReadAll(resp.Body)
// 	if err != nil {
// 		return fmt.Errorf("Error reading response body: %v", err)
// 	}
//
// 	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
// 		return fmt.Errorf("Unexpected status Code: %d, response: %s", resp.StatusCode, string(body))
// 	}
//
// 	return nil
// }

func DeleteTrigger(baseURL string, triggerID int) error {
	log.Printf("API:DeleteTrigger ID: %d", triggerID)

	payload := struct {
		TriggerID int `json:"trigger_id"`
	}{
		TriggerID: triggerID,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling request payload: %v", err)
	}
	log.Printf("Sending payload: %s", string(jsonData))

	req, err := http.NewRequest(http.MethodDelete, baseURL+"/delete-trigger", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

func UpdateTrigger(baseURL string, triggerID int, updates map[string]interface{}) error {
	log.Printf("API:UpdateTrigger ID: %d with updates: %+v", triggerID, updates)

	url := fmt.Sprintf("%s/update-trigger/%d", baseURL, triggerID)

	jsonData, err := json.Marshal(updates)
	if err != nil {
		return fmt.Errorf("error marshaling request payload: %v", err)
	}
	log.Printf("Sending payload: %s", string(jsonData))

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

func CreateNewTrade(baseURL string, order model.TradeBlock) error {
	log.Printf("API:CreateTradeGroup\n%+v", order)
	url := baseURL + "/new_trade"

	jsonData, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("Error marshaling request payload: %v", err)
	}
	log.Printf("Sending payload: %s", string(jsonData))

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("Error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Error sending request: %v", err)
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Error reading response body: %v", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("Unexpected status code: %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

func GetAvailableProducts(baseURL string, xchID int, q, sort, dir string, limit, offset int) (model.AvailableProductResponse, error) {
	params := url.Values{}
	params.Set("xch_id", strconv.Itoa(xchID))
	if q != "" {
		params.Set("q", q)
	}
	if sort == "" {
		sort = "volume"
	}
	params.Set("sort", sort)
	if dir == "" {
		dir = "desc"
	}
	params.Set("dir", dir)
	if limit <= 0 {
		limit = 50
	}
	params.Set("limit", strconv.Itoa(limit))
	if offset < 0 {
		offset = 0
	}
	params.Set("offset", strconv.Itoa(offset))

	endpoint := baseURL + "/available-products?" + params.Encode()
	resp, err := http.Get(endpoint)
	if err != nil {
		return model.AvailableProductResponse{}, fmt.Errorf("error retrieving URL: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return model.AvailableProductResponse{}, fmt.Errorf("error reading response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return model.AvailableProductResponse{}, fmt.Errorf("status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var result model.AvailableProductResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return model.AvailableProductResponse{}, fmt.Errorf("error unmarshalling available products: %v", err)
	}
	if result.Products == nil {
		result.Products = []model.Product{}
	}
	return result, nil
}

func AddToWatchlist(baseURL string, exchangeID int, productID string) error {
	log.Printf("API:AddToWatchlist xch_id=%d product_id=%s", exchangeID, productID)
	url := baseURL + "/add-to-watchlist"

	// Create the request payload
	payload := struct {
		ExchangeID int    `json:"xch_id"`
		ProductID  string `json:"product_id"`
	}{
		ExchangeID: exchangeID,
		ProductID:  productID,
	}

	// Marshal the payload to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling request payload: %v", err)
	}
	log.Printf("Sending payload: %s", string(jsonData))

	// Create a new PUT request
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")

	// Create HTTP client and send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}

	// Check response status
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("unexpected status code: %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

func GetCandles(product, timeframe, exchange string) ([]model.Candle, error) {
	fmt.Println("Get Candles", product, timeframe, exchange)
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file:", err)
		// Decide whether to return or continue based on your requirements
	}

	baseurl := os.Getenv("URL")

	u, err := url.Parse(baseurl)
	if err != nil {
		return nil, fmt.Errorf("Error parsing base url request: %v", err)
	}

	u.Path = "/candles"
	q := u.Query()
	q.Set("product", product)
	q.Set("timeframe", timeframe)
	q.Set("exchange", exchange)
	u.RawQuery = q.Encode()

	// fmt.Println("Request URL:", u.String())
	resp, err := http.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("Error retrieving URL: %v", err)
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Status Code: %d, Body: %s", resp.StatusCode, string(body))
	}

	var candles []model.Candle
	err = json.Unmarshal(body, &candles)

	if err != nil {
		return nil, fmt.Errorf("Error unmarshalling JSON: %v", err)
	}

	// fmt.Println("\n-------------------------------------\n", candles)

	reverseCandles(candles)

	// log.Println("Get Candles Finished", len(candles))
	// for _, candle := range candles {
	// 	log.Println(candle, "\n")
	// }

	return candles, nil
}

func GetAlerts(baseURL string) ([]byte, error) {
	resp, err := http.Get(baseURL + "/alerts")
	if err != nil {
		return nil, fmt.Errorf("Error retrieving alerts: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading alerts response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Status Code: %d, Body: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func reverseCandles(candles []model.Candle) {
	for i, j := 0, len(candles)-1; i < j; i, j = i+1, j-1 {
		candles[i], candles[j] = candles[j], candles[i]
	}
}
