package taller

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	ErrMinutosNoNumericos  = errors.New("los minutos no son un número")
	ErrDuracionInvalida    = errors.New("la duración debe ser mayor que cero")
	ErrUsaElevadorInvalido = errors.New("usa_elevador debe ser true o false")
	ErrNombreVacio         = errors.New("el nombre del tipo está vacío")
	ErrNombreRepetido      = errors.New("el nombre del tipo está repetido")
	ErrFilaIncompleta      = errors.New("la fila no tiene tres columnas")
)

func leerFilas(ruta string) ([][]string, error) {
	fichero, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer fichero.Close()

	lector := csv.NewReader(fichero)
	lector.FieldsPerRecord = -1
	_, err = lector.Read() 
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var filas [][]string
	for {
		fila, err := lector.Read()
		if errors.Is(err, io.EOF) {
			return filas, nil
		}
		if err != nil {
			return nil, err
		}
		linea, _ := lector.FieldPos(0)
		for len(filas) < linea-2 {
			filas = append(filas, nil)
		}
		filas = append(filas, fila)
	}
}

func leerDuracion(texto string) (time.Duration, error) {
	minutos, err := strconv.Atoi(strings.TrimSpace(texto))
	if err != nil {
		return 0, ErrMinutosNoNumericos
	}
	if minutos <= 0 {
		return 0, ErrDuracionInvalida
	}
	return time.Duration(minutos) * time.Minute, nil
}

func convertirFila(fila []string) (TipoReparacion, error) {
	if len(fila) != 3 {
		return TipoReparacion{}, ErrFilaIncompleta
	}
	nombre := strings.TrimSpace(fila[0])
	if nombre == "" {
		return TipoReparacion{}, ErrNombreVacio
	}
	duracion, err := leerDuracion(fila[1])
	if err != nil {
		return TipoReparacion{}, err
	}
	usaElevador, err := strconv.ParseBool(strings.TrimSpace(fila[2]))
	if err != nil {
		return TipoReparacion{}, ErrUsaElevadorInvalido
	}
	return TipoReparacion{nombreEnCatalogo: nombre, duracion: duracion, usaElevador: usaElevador}, nil
}

func tiposDesdeFilas(filas [][]string) (map[string]TipoReparacion, error) {
	tipos := make(map[string]TipoReparacion, len(filas))
	for i, fila := range filas {
		if fila == nil {
			continue
		}
		tipo, err := convertirFila(fila)
		if err != nil {
			return nil, fmt.Errorf("línea %d: %w", i+2, err)
		}
		if _, repetido := tipos[tipo.nombreEnCatalogo]; repetido {
			return nil, fmt.Errorf("línea %d: %w", i+2, ErrNombreRepetido)
		}
		tipos[tipo.nombreEnCatalogo] = tipo
	}
	return tipos, nil
}
