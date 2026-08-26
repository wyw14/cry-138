package vent

import (
	"errors"

	"github.com/wyw14/cry-138/internal/model"
)

type Recovery struct {
	coordinator *Coordinator
}

func NewRecovery(coordinator *Coordinator) *Recovery {
	return &Recovery{coordinator: coordinator}
}

func (r *Recovery) Restore(commands []model.Command, proofs []model.Proof) error {
	byCommand := make(map[string]model.Proof)
	for _, proof := range proofs {
		byCommand[proof.CommandID] = proof
	}
	for _, command := range commands {
		if command.Action != "close" {
			continue
		}
		r.coordinator.mu.Lock()
		r.coordinator.commands[command.Equipment] = command
		r.coordinator.mu.Unlock()
		proof, ok := byCommand[command.ID]
		if !ok {
			continue
		}
		if err := r.coordinator.AcceptClosed(command.Equipment, proof); err != nil {
			return err
		}
	}
	return nil
}

func (r *Recovery) ResumeAllowed(valveID, campaignID string) error {
	command, proof := r.coordinator.Current(valveID)
	if command.CampaignID != campaignID || proof.CommandID != command.ID || !proof.Accepted {
		return errors.New("current vent closure proof is missing")
	}
	return nil
}
