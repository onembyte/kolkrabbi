package protocol

import (
	"encoding/json"
	"fmt"
)

// RecoveryFailedData reports an exceptional write failure. Durable means the
// compressed recovery point exists and only its compatibility mirror failed.
type RecoveryFailedData struct {
	Code    string `json:"code"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
	Durable bool   `json:"durable"`
}

func validateRecoveryFailed(event EventType, raw json.RawMessage) error {
	var data struct {
		RecoveryFailedData
		Durable *bool `json:"durable"`
	}
	if err := eventPayload(event, raw, &data); err != nil {
		return err
	}
	if data.Code != "recovery_save_failed" || data.Message == "" || data.Durable == nil {
		return fmt.Errorf("protocol: %s requires code, message and durable", event)
	}
	switch data.Reason {
	case "pause", "limit", "error", "resume":
		return nil
	}
	return fmt.Errorf("protocol: %s reason is not defined", event)
}
