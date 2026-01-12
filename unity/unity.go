package unity

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

const baseURL = "http://localhost:8081"

var currentUnityData UnitySceneData

// ViewImageData defines the structure for the image data from Unity.
type ViewImageData struct {
	Image string `json:"image"`
}

// UnitySceneData defines the structure of the data received from Unity.
type UnitySceneData struct {
	Hierarchy      string `json:"hierarchy"`
	SelectedObject struct {
		Name       string   `json:"name"`
		Tag        string   `json:"tag"`
		Layer      string   `json:"layer"`
		Position   string   `json:"position"`
		Components []string `json:"components"`
	} `json:"selectedObject"`
	Logs []struct {
		LogMessage string `json:"logMessage"`
		LogType    string `json:"logType"`
	} `json:"logs"`
	ImageData string `json:"image"`
}

// CurrentUnityData returns the most recently received data from Unity.
func CurrentUnityData() *UnitySceneData {
	return &currentUnityData
}

// reset currentUnityData
func ResetCurrentUnityData() {
	currentUnityData = UnitySceneData{}
}

// GetLog sends a GET request to the /get_log endpoint
func GetLog() error {
	resp, err := http.Get(baseURL + "/get_log")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&currentUnityData); err == nil {
		log.Printf("Received data from Unity for currentUnityData.Logs: %s", currentUnityData.Logs)
	}
	return nil
}

// OutLog sends a POST request to the /out_log endpoint
func OutLog(logMessage string) error {
	_, err := http.Post(baseURL+"/out_log", "text/plain", bytes.NewBufferString(logMessage))
	return err
}

// GetHierarchy sends a GET request to the /hierarchy endpoint
func GetHierarchy() error {
	resp, err := http.Get(baseURL + "/hierarchy")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&currentUnityData); err == nil {
		log.Printf("Received data from Unity for currentUnityData.Hierarchy: %s", currentUnityData.Hierarchy)
	}
	return nil
}

// GetViewImage sends a GET request to the /get_view_image endpoint
func GetViewImage() error {
	resp, err := http.Get(baseURL + "/get_view_image")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var viewImage ViewImageData
	if err := json.Unmarshal(body, &viewImage); err != nil {
		return err
	}
	currentUnityData.ImageData = viewImage.Image
	log.Printf("Received image data from Unity.")
	return nil
}
