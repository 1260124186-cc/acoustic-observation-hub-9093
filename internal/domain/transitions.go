package domain

import "fmt"

func CanAddRecording(state ObservationState) bool {
	return state == StateCollecting
}

func CanAnalyze(observation Observation) error {
	if observation.State != StateCollecting {
		return fmt.Errorf("observation %s is not ready for analysis", observation.ID)
	}
	if observation.RecordingCount == 0 {
		return fmt.Errorf("observation %s has no recordings", observation.ID)
	}
	return nil
}

func CanClose(state ObservationState) bool {
	return state == StateAnalyzing || state == StateReported
}

func NextState(current ObservationState, action string) (ObservationState, error) {
	switch action {
	case "open":
		if current == StateDraft {
			return StateCollecting, nil
		}
	case "analyze":
		if current == StateCollecting {
			return StateAnalyzing, nil
		}
	case "report":
		if current == StateAnalyzing {
			return StateReported, nil
		}
	case "close":
		if current == StateAnalyzing || current == StateReported {
			return StateClosed, nil
		}
	case "archive":
		if current == StateAnalyzing || current == StateReported {
			return StateClosed, nil
		}
	}
	return current, fmt.Errorf("cannot %s observation in %s state", action, current)
}

func IsTerminal(state ObservationState) bool {
	return state == StateClosed
}
