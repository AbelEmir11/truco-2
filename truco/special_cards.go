package truco

import (
	"encoding/json"
	"os"
	"errors"
	"time"
)

type Suit string

const (
	Spada Suit = "espada"
	Basto Suit = "basto"
	Copa  Suit = "copa"
	Oro   Suit = "oro"
)

type SpecialType string
const (
	Instant  SpecialType = "Instant"
	Equip    SpecialType = "Equip"
	Trigger  SpecialType = "Trigger"
	Modifier SpecialType = "Modifier"
)

type EffectKind string
const (
	EffectChangeSuit      EffectKind = "change_suit"
	EffectSwapWithDeckTop EffectKind = "swap_with_deck_top"
	EffectBlockTruco      EffectKind = "block_truco"
	EffectBuffCardValue   EffectKind = "buff_card_value"
	EffectForceReveal     EffectKind = "force_reveal_played_card"
	EffectForceMaxStrength EffectKind = "force_max_strength"
)

type EffectParams map[string]interface{}

type SpecialCard struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Type        SpecialType  `json:"type"`
	Rarity      string       `json:"rarity"`
	Cost        int          `json:"cost"`
	Description string       `json:"description"`
	EffectKind  EffectKind   `json:"effect_kind"`
	Params      EffectParams `json:"params"`
	CreatedAt   time.Time    `json:"-"`
}

func LoadSpecialCardsFromFile(path string) ([]SpecialCard, error) {
	f, err := os.Open(path)
	if err != nil { return nil, err }
	defer f.Close()
	var cards []SpecialCard
	if err := json.NewDecoder(f).Decode(&cards); err != nil { return nil, err }
	for i := range cards { cards[i].CreatedAt = time.Now() }
	return cards, nil
}

// Helper find
func FindSpecialByID(cards []SpecialCard, id string) (*SpecialCard, error) {
	for i := range cards {
		if cards[i].ID == id { return &cards[i], nil }
	}
	return nil, errors.New("special card not found")
}
