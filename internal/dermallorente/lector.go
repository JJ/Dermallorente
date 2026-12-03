cat > internal/dermallorente/lector.go <<'EOF'
package dermallorente

import "io"

type Magnitud string

const (
	MagnitudTemperatura Magnitud = "temperatura"
	MagnitudHumedad     Magnitud = "humedad"
	MagnitudIndiceUV    Magnitud = "indice_uv"
	MagnitudCalidadAire Magnitud = "calidad_aire"
)

type Dato struct {
	Clave    ClaveSituacion
	Magnitud Magnitud
	Valor    float64
}

type Lector interface {
	Leer(r io.Reader) ([]Dato, error)
}
EOF