package truco

import (
	"errors"
	"math/rand"
	"time"
)

// Target is a small struct to indicate target card/player indexes
type Target struct {
	PlayerID  int `json:"player_id"`
	CardIndex int `json:"card_index"`
	NewSuit   Suit `json:"new_suit"`
}

// Simple temporary effect record
type TempEffect struct {
	Kind      string
	PlayerID  int
	CardIndex int
	Amount    int
	RoundsLeft int
}

func init() { rand.Seed(time.Now().UnixNano()) }

// ApplySpecialCard aplica la carta especial sobre el estado del juego
func (g *GameState) ApplySpecialCard(playerID int, sc SpecialCard, target *Target) error {
	// Validaciones: que el jugador tenga la carta, costos, etc.
	if !g.PlayerHasSpecial(playerID, sc.ID) {
		return errors.New("player does not own that special card")
	}

	switch sc.EffectKind {
	case EffectChangeSuit:
		if target == nil { return errors.New("target required for change_suit") }
		if target.PlayerID != playerID {
			return errors.New("can only change suit of own card (current rule)")
		}
		card := &g.Players[playerID].Hand[target.CardIndex]
		if card == nil { return errors.New("invalid card index") }
		// cambiar pinta (si el param incluye new_suit usarlo)
		if target.NewSuit != "" {
			card.Suit = string(target.NewSuit)
		} else {
			// fallback: random suit different to current
			card.Suit = randomSuitExcept(card.Suit)
		}
	case EffectSwapWithDeckTop:
		// sacar tope del mazo, intercambiar con la carta indicada
		if target == nil { return errors.New("target required for swap_with_deck_top") }
		if len(g.Deck) == 0 { return errors.New("deck empty") }
		top := g.Deck[0]
		g.Deck = g.Deck[1:]
		g.Players[playerID].Hand[target.CardIndex], top = top, g.Players[playerID].Hand[target.CardIndex]
		// el top anterior va a la mano; el reemplazado al descarte
		g.Discard = append(g.Discard, top)
	case EffectBlockTruco:
		rounds := 1
		if v, ok := sc.Params["rounds"].(float64); ok { rounds = int(v) }
		g.Players[target.PlayerID].CantTrucoUntil = g.Round + rounds
	case EffectBuffCardValue:
		amount := 1
		if v, ok := sc.Params["amount"].(float64); ok { amount = int(v) }
		g.TempEffects = append(g.TempEffects, TempEffect{
			Kind: "buff",
			PlayerID: playerID,
			CardIndex: target.CardIndex,
			Amount: amount,
			RoundsLeft: 1,
		})
	case EffectForceReveal:
		// Forzamos que la carta jugada esta ronda sea visible (guardamos flag)
		g.Players[target.PlayerID].ForceRevealNext = true
	case EffectForceMaxStrength:
		// Damos un buff temporal muy grande: lo tratamos como un flag
		g.TempEffects = append(g.TempEffects, TempEffect{
			Kind: "force_max",
			PlayerID: playerID,
			CardIndex: target.CardIndex,
			Amount: 1000,
			RoundsLeft: 1,
		})
	default:
		return errors.New("effect kind not implemented")
	}

	// remover special del jugador
	g.RemoveSpecialFromPlayer(playerID, sc.ID)

	// registrar uso en logs
	g.LogEvent(playerID, "played_special", sc.ID)
	return nil
}

// util random suit
func randomSuitExcept(curr string) string {
	suits := []string{"espada","basto","copa","oro"}
	for {
		i := rand.Intn(len(suits))
		if suits[i] != curr { return suits[i] }
	}
}
