package truco

import (
	"testing"
	"yourmodule/truco"
)

func TestApplyChangeSuit(t *testing.T) {
	game := truco.NewTestGame() // suponiendo helper de test; si no lo tenés crea uno simple
	player := 0
	// preparar mano: asumo carta 0 existe
	cardBefore := game.Players[player].Hand[0].Suit
	sc := truco.SpecialCard{ID:"s001", EffectKind: truco.EffectChangeSuit}
	target := &truco.Target{PlayerID: player, CardIndex: 0, NewSuit: truco.Spada}
	if err := game.ApplySpecialCard(player, sc, target); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if game.Players[player].Hand[0].Suit != string(truco.Spada) {
		t.Fatalf("expected suit changed from %v to %v", cardBefore, game.Players[player].Hand[0].Suit)
	}
}
