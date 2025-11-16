package controller

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slavpanel/app/api/models"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (c Controller) MetadataReader(ctx *gin.Context) {
	if ctx.Request.Method == http.MethodPost {

		var metadataList []models.MetadataEntry
		var previous []string
		session := sessions.Default(ctx)

		// Check for session-stored previous uploads
		if ctx.PostForm("clearPrevious") != "true" {
			if val := session.Get("ImageList"); val != nil {
				if list, ok := val.([]string); ok {
					previous = list
					//logrus.Debugln("Retrieved previous images from session:", len(previous))
				}
			}
		}

		// Handle form submission
		form, err := ctx.MultipartForm()
		if err != nil {
			log.Println("Error uploading file:", err)
			data := gin.H{
				"Title":      "Metadata Reader",
				"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
				"IsAdmin":    ctx.GetBool("IsAdmin"),
				"Username":   ctx.GetString("Username"),
				"Error":      "Failed to upload file.",
			}
			ctx.HTML(http.StatusOK, "metadata_reader", data)
			return
		}

		files := form.File["image"]

		// Save the uploaded file to the "metadata_upload" folder
		uploadDir := "/mnt/mainDrive/aiRelated/metadata_upload"
		if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
			logrus.Errorln("Error creating upload directory:", err)
			data := gin.H{
				"Title":      "Metadata Reader",
				"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
				"IsAdmin":    ctx.GetBool("IsAdmin"),
				"Username":   ctx.GetString("Username"),
				"Error":      "Internal server error.",
			}
			ctx.HTML(http.StatusOK, "metadata_reader", data)
			return
		}

		for i := len(files) - 1; i >= 0; i-- { //reversing order to prepare newest first
			file := files[i]

			filePath := filepath.Join(uploadDir, file.Filename)
			if err := ctx.SaveUploadedFile(file, filePath); err != nil {
				logrus.Errorln("Error saving file:", err)
				continue
			}
			previous = append([]string{file.Filename}, previous...)
		}

		session.Set("ImageList", previous)
		if err := session.Save(); err != nil {
			logrus.Errorln("session save failed:", err)
		}

		for _, imageName := range previous {
			imgPath := filepath.Join(uploadDir, imageName)

			metadata, err := extractMetadata(imgPath)
			if err != nil {
				log.Println("Error extracting metadata:", err)
				continue
			}

			parsedParams := parseGenParams(metadata)
			if parsedParams.PosPrompt == "" {
				parsedParams.NoFormatingMetadata = metadata
			}
			parsedParams.Raw = metadata

			metadataList = append(metadataList, models.MetadataEntry{
				ImageName: imageName,
				Metadata:  parsedParams,
			})
		}

		// Prepare data for the template
		data := gin.H{
			"Title":        "Metadata Reader",
			"IsLoggedIn":   ctx.GetBool("IsLoggedIn"),
			"IsAdmin":      ctx.GetBool("IsAdmin"),
			"Username":     ctx.GetString("Username"),
			"MetadataList": metadataList,
		}

		ctx.HTML(http.StatusOK, "metadata_reader", data)
	} else {
		// Handle GET request
		session := sessions.Default(ctx)
		session.Delete("ImageList")
		session.Save()

		data := gin.H{
			"Title":      "Metadata Reader",
			"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
			"IsAdmin":    ctx.GetBool("IsAdmin"),
			"Username":   ctx.GetString("Username"),
		}
		ctx.HTML(http.StatusOK, "metadata_reader", data)
	}
}

func (c Controller) MetadataDir(ctx *gin.Context) {

	dir := ctx.Param("filepath")
	mainDir := "/mnt/mainDrive/aiRelated"
	finalDir := mainDir + dir

	var images []map[string]interface{}

	err := filepath.Walk(finalDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && isImageFile(path) {
			// Extract metadata using exiftool
			metadata, err := extractMetadata(path)
			if err != nil {
				fmt.Println("Error extracting metadata:", err)
				return nil
			}

			//parsedMetadata := parseGenParams(metadata)

			re := regexp.MustCompile(`<[^>]+>`)
			matches := re.FindAllString(metadata, -1)
			var result strings.Builder
			for _, match := range matches {
				result.WriteString(match)
			}
			finalString := result.String()

			// Prepare image data
			imgData := make(map[string]interface{})
			imgData["filename"] = info.Name()
			imgData["path"] = path
			imgData["metadata"] = metadata
			imgData["loras"] = finalString
			imgData["imgDir"] = dir

			images = append(images, imgData)
		}
		return nil
	})

	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	data := gin.H{
		"Title":      "Metadata Dir",
		"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
		"IsAdmin":    ctx.GetBool("IsAdmin"),
		"Username":   ctx.GetString("Username"),
		"images":     images,
	}

	// Send the images and metadata to the frontend
	ctx.HTML(200, "metadata_dir", data)

}

// Helper function to check if a file is an image based on extension
func isImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif"
}

// Function to extract metadata using exiftool
func extractMetadata(imagePath string) (string, error) {
	commandArgs := []string{
		//"-j", // JSON output
		"-ImageSize",
		"-UserComment",
		"-Parameters",
		imagePath,
	}

	out, err := exec.Command("exiftool", commandArgs...).Output()
	if err != nil {
		return "", err
	}

	return string(out), nil
}

func parseGenParams(meta string) models.GenParams {
	if strings.Contains(meta, `\u0022prompt\u0022:\u0022`) {
		return parseEscapedJSONPrompt(meta)
	}
	return parseStandardPrompt(meta)
}

func parseStandardPrompt(meta string) models.GenParams {

	loras, embeddings := extractCivitaiResources(meta)

	return models.GenParams{
		ImgSize:      get(`Image Size\s+:\s+([^\n]+)`)(meta),
		Steps:        get(`Steps:\s*(\d+)`)(meta),
		Sampler:      get(`Sampler:\s*([^,]+)`)(meta),
		ScheduleType: get(`Schedule type:\s*([^,]+)`)(meta),
		CFG_Scale:    get(`CFG scale:\s*([^,]+)`)(meta),
		Seed:         get(`Seed:\s*([^,]+)`)(meta),
		Model:        getModel(meta),
		PosPrompt:    extractPrompt(meta, false),
		NegPrompt:    extractPrompt(meta, true),
		LoRAs:        loras,
		Embeddings:   embeddings,
	}
}

func get(pattern string) func(string) string {
	return func(s string) string {
		re := regexp.MustCompile(pattern)
		match := re.FindStringSubmatch(s)
		if len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
		return ""
	}
}

func getModel(meta string) string {
	// Try old-style Model: line first
	re := regexp.MustCompile(`Model:\s*([^\n,]+)`)
	match := re.FindStringSubmatch(meta)
	if len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	// Fallback: extract modelName and modelVersionName from JSON block
	reName := regexp.MustCompile(`"type":"checkpoint".+?"modelName":"([^"]+)"`)
	reVersion := regexp.MustCompile(`"type":"checkpoint".+?"modelVersionName":"([^"]+)"`)

	nameMatch := reName.FindStringSubmatch(meta)
	versionMatch := reVersion.FindStringSubmatch(meta)

	name := ""
	version := ""

	if len(nameMatch) > 1 {
		name = nameMatch[1]
	}
	if len(versionMatch) > 1 {
		version = versionMatch[1]
	}

	if name != "" && version != "" {
		return fmt.Sprintf("%s %s", name, version)
	} else if name != "" {
		return name
	}
	return ""
}

// for my prompt style and the good prompt style from civitai
func extractPrompt(meta string, negative bool) string {
	start := -1
	if strings.Contains(meta, "Parameters") {
		start = strings.Index(meta, "Parameters")
	} else if strings.Contains(meta, "User Comment") {
		start = strings.Index(meta, "User Comment")
	}

	if start == -1 {
		return ""
	}

	if negative {
		// Find where Negative prompt starts
		startIdx := strings.Index(meta[start:], "Negative prompt:")
		if startIdx == -1 {
			startIdx = strings.Index(meta[start:], ".Negative prompt:")
			if startIdx == -1 {
				return ""
			}
			startIdx += 1 // skip dot
		}
		startIdx += start // offset back into meta

		endIdx := strings.Index(meta[startIdx:], "Steps:")
		if endIdx == -1 {
			endIdx = len(meta)
		} else {
			endIdx += startIdx
		}

		return strings.TrimSpace(meta[startIdx+len("Negative prompt:") : endIdx])
	}

	// POSITIVE prompt (when negative == false)
	end := strings.Index(meta, "Negative prompt:")
	if end == -1 {
		end = strings.Index(meta, ".Negative prompt:")
	}
	if end == -1 {
		end = strings.Index(meta[start:], "Steps:")
		if end != -1 {
			end += start
		} else {
			end = len(meta)
		}
	}

	// Bounds checking to prevent slice panic
	if start >= len(meta) || end < start || end > len(meta) {
		return ""
	}

	posPrompt := meta[start:end]
	posPrompt = strings.Replace(posPrompt, "Parameters                      :", "", 1)
	posPrompt = strings.Replace(posPrompt, "User Comment                    :", "", 1)

	return strings.TrimSpace(posPrompt)
}

// for the cringe civitai prompts
func parseEscapedJSONPrompt(meta string) models.GenParams {
	// Match the entire extraMetadata block (non-greedy up to the closing quote)
	re := regexp.MustCompile(`"extraMetadata":"(.*?)"`)
	matches := re.FindStringSubmatch(meta)
	if len(matches) < 2 {
		log.Println("extraMetadata not found or malformed")
		return models.GenParams{}
	}

	escaped := matches[1]

	// Unescape JSON (handle \u0022 → " and remove double escapes)
	unescaped := strings.ReplaceAll(escaped, `\u0022`, `"`)
	unescaped = strings.ReplaceAll(unescaped, `\\`, ``)

	// For debugging: log.Println("Unescaped JSON:", unescaped)

	var parsed struct {
		Prompt         string  `json:"prompt"`
		NegativePrompt string  `json:"negativePrompt"`
		Steps          int     `json:"steps"`
		CFGScale       float64 `json:"cfgScale"`
		Sampler        string  `json:"sampler"`
		Seed           int64   `json:"seed"`
	}

	if err := json.Unmarshal([]byte(unescaped), &parsed); err != nil {
		log.Println("Failed to unmarshal JSON:", err)
		return models.GenParams{}
	}

	return models.GenParams{
		ImgSize:   get(`Image Size\s+:\s+([^\n]+)`)(meta),
		PosPrompt: parsed.Prompt,
		NegPrompt: parsed.NegativePrompt,
		Steps:     fmt.Sprintf("%d", parsed.Steps),
		CFG_Scale: fmt.Sprintf("%g", parsed.CFGScale),
		Sampler:   parsed.Sampler,
		Seed:      fmt.Sprintf("%d", parsed.Seed),
		Model:     getModel(meta),
	}
}

func extractCivitaiResources(meta string) (loras, embeds []string) {
	startKey := "Civitai resources:"
	start := strings.Index(meta, startKey)
	if start == -1 {
		log.Println("Civitai resources not found")
		return
	}

	// Find the start of the JSON array
	start = strings.Index(meta[start:], "[") + start
	if start == -1 {
		log.Println("No opening [ for Civitai resources")
		return
	}

	// Walk through string to find the matching closing ]
	bracketCount := 1
	end := start + 1
	for end < len(meta) && bracketCount > 0 {
		switch meta[end] {
		case '[':
			bracketCount++
		case ']':
			bracketCount--
		}
		end++
	}

	if bracketCount != 0 {
		log.Println("Unbalanced brackets in Civitai resources")
		return
	}

	raw := meta[start:end] // get JSON array slice

	// Clean up
	raw = strings.ReplaceAll(raw, `\u0022`, `"`)
	raw = strings.ReplaceAll(raw, `\\`, ``)

	var resources []struct {
		Type             string  `json:"type"`
		ModelName        string  `json:"modelName"`
		ModelVersionName string  `json:"modelVersionName"`
		Weight           float64 `json:"weight,omitempty"`
	}

	if err := json.Unmarshal([]byte(raw), &resources); err != nil {
		log.Println("Failed to parse Civitai resources JSON:", err)
		log.Println("RAW:", raw)
		return
	}

	for _, r := range resources {
		formatted := fmt.Sprintf("%s %s", r.ModelName, r.ModelVersionName)
		if r.Weight != 0 {
			formatted += fmt.Sprintf(" (weight %.2f)", r.Weight)
		}

		switch r.Type {
		case "lora":
			loras = append(loras, formatted)
		case "embed":
			embeds = append(embeds, formatted)
		}
	}

	return
}
