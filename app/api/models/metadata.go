package models

type GenParams struct {
	ImgSize             string
	PosPrompt           string
	NegPrompt           string
	Steps               string
	Sampler             string
	ScheduleType        string
	CFG_Scale           string
	Seed                string
	Model               string
	Other               string
	NoFormatingMetadata string
	LoRAs               []string
	Embeddings          []string
	Raw                 string `json:"-"`
}

type MetadataEntry struct {
	ImageName string    `json:"imageName"`
	Metadata  GenParams `json:"metadata"`
	Pose      string    `json:"pose"`
	Action    string    `json:"action"`
}
