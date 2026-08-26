package vent

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-138/internal/model"
)

type Coordinator struct {
	mu       sync.RWMutex
	commands map[string]model.Command
	proofs   map[string]model.Proof
}

func NewCoordinator() *Coordinator {
	return &Coordinator{commands: make(map[string]model.Command), proofs: make(map[string]model.Proof)}
}

func (c *Coordinator) BeginClose(campaignID, valveID string, epoch int64, now time.Time) model.Command {
	c.mu.Lock()
	defer c.mu.Unlock()
	command := model.Command{
		ID: uuid.NewString(), CampaignID: campaignID, Equipment: valveID,
		Epoch: epoch, Action: "close", IssuedAt: now,
	}
	c.commands[valveID] = command
	delete(c.proofs, valveID)
	return command
}

func (c *Coordinator) AcceptClosed(valveID string, proof model.Proof) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	command, ok := c.commands[valveID]
	if !ok {
		return errors.New("vent close command not found")
	}
	if proof.CommandID != command.ID || proof.CampaignID != command.CampaignID {
		return errors.New("vent closure proof belongs to a prior command")
	}
	if proof.Kind != "closed" || !proof.Accepted {
		return errors.New("vent closure proof is not accepted")
	}
	c.proofs[valveID] = proof
	return nil
}

func (c *Coordinator) Isolated(valveID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	command, commandOK := c.commands[valveID]
	proof, proofOK := c.proofs[valveID]
	return commandOK && proofOK && proof.CommandID == command.ID && proof.Accepted
}

func (c *Coordinator) Current(valveID string) (model.Command, model.Proof) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.commands[valveID], c.proofs[valveID]
}
