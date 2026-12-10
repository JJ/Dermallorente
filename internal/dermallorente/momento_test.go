package dermallorente

import (
	"testing"
	"time"
)

func TestNewMomentoDescartaMinutosYSegundos(t *testing.T) {
	instante := time.Date(2026, time.July, 15, 6, 45, 30, 0, time.UTC)

	momento := NewMomento(instante)

	if momento != enJulio(15, 6) {
		t.Errorf("NewMomento(%v) = %+v, se esperaba %+v", instante, momento, enJulio(15, 6))
	}
}
