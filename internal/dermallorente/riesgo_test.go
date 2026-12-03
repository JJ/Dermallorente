package dermallorente

import "testing"

func TestEvaluarRiesgoCutaneo_Bajo(t *testing.T) {
	nivel, err := EvaluarRiesgoCutaneo(25, 50, 10)
	if err != nil {
		t.Fatalf("EvaluarRiesgoCutaneo() error = %v, want nil", err)
	}
	if nivel != RiesgoBajo {
		t.Fatalf("EvaluarRiesgoCutaneo() = %q, want %q", nivel, RiesgoBajo)
	}
}

func TestEvaluarRiesgoCutaneo_AltoYModerado(t *testing.T) {
	t.Run("alto por humedad", func(t *testing.T) {
		nivel, err := EvaluarRiesgoCutaneo(20, 15, 5)
		if err != nil {
			t.Fatalf("EvaluarRiesgoCutaneo() error = %v, want nil", err)
		}
		if nivel != RiesgoAlto {
			t.Fatalf("EvaluarRiesgoCutaneo() = %q, want %q", nivel, RiesgoAlto)
		}
	})

	t.Run("moderado por temperatura", func(t *testing.T) {
		nivel, err := EvaluarRiesgoCutaneo(11, 60, 15)
		if err != nil {
			t.Fatalf("EvaluarRiesgoCutaneo() error = %v, want nil", err)
		}
		if nivel != RiesgoModerado {
			t.Fatalf("EvaluarRiesgoCutaneo() = %q, want %q", nivel, RiesgoModerado)
		}
	})
}

func TestEvaluarRiesgoCutaneo_Extremo(t *testing.T) {
	nivel, err := EvaluarRiesgoCutaneo(9, 10, 25)
	if err != nil {
		t.Fatalf("EvaluarRiesgoCutaneo() error = %v, want nil", err)
	}
	if nivel != RiesgoExtremo {
		t.Fatalf("EvaluarRiesgoCutaneo() = %q, want %q", nivel, RiesgoExtremo)
	}
}

func TestEvaluarRiesgoCutaneo_HumedadFueraDeRango(t *testing.T) {
	_, err := EvaluarRiesgoCutaneo(20, 101, 10)
	if err == nil {
		t.Fatal("EvaluarRiesgoCutaneo() error = nil, want non-nil")
	}
}
