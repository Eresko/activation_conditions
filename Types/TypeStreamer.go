package Types

type StreamerType struct {
	Id                      int      `json:"id,omitempty"`
	CampaignId              int      `json:"campaignId,omitempty"`
	StreamerAccountId       int      `json:"streamerAccountId,omitempty"`
	Login                   string   `json:"login,omitempty"`
	TriggerType             string   `json:"trigger_type,omitempty"`
	Topic                   string   `json:"topic,omitempty"`
	Topics                  []string `json:"topics,omitempty"`
	AccessTokenIsValid      bool     `json:"access_token_is_valid,omitempty"`
	StreamerExternalId      string   `json:"streamer_external_id,omitempty"`
	Status                  string   `json:"status,omitempty"`
	DisplaysLimitNotReached bool     `json:"displays_limit_not_reached,omitempty"`
	DelayFromStartExpired   bool     `json:"delay_from_start_expired,omitempty"`
	StartChainOverlay       bool     `json:"start_chain_overlay,omitempty"`
	FrequencyTimeoutExpired bool     `json:"frequency_timeout_expired,omitempty"`
}

type clientsDetailsType struct {
	Width       int
	Height      int
	AspectRatio string
}

type StreamerStatusType struct {
	Message             string               `json:"message,omitempty"`
	NumberOfClients     int                  `json:"numberOfClients,omitempty"`
	ClientsDetails      []clientsDetailsType `json:"clientsDetails,omitempty"`
	OverlayConnected    bool                 `json:"overlayConnected,omitempty"`
	DesktopAppConnected bool                 `json:"desktopAppConnected,omitempty"`
}
type Condition struct {
	Online                    bool
	TriggerType               bool
	GameIsFromList            bool
	CampaignSpecificGames     bool
	TopicIsInList             bool
	AccessTokenIsValid        bool
	StreamerOverlayActive     bool
	AspectRatioIs169          bool
	ParticipationStatusActive bool
	DisplaysLimitNotReached   bool
	DelayFromStartExpired     bool
	FrequencyTimeoutExpired   bool
	StartChainOverlay         bool
}
type ConditionResult struct {
	ParticipationId int
	Type            string
	StreamerName    string
	Passed          bool
	PassedFrequency bool
	Condition       Condition
}
