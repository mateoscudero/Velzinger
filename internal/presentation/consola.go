package presentation

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Consola envuelve la lectura de teclado. Si la entrada se cierra
// (Ctrl+D / fin de archivo) lo recuerda en "cerrada" para que los menús
// terminen en vez de repetirse sin fin.
type Consola struct {
	lector  *bufio.Reader
	cerrada bool
}

func NuevaConsola(r io.Reader) *Consola {
	return &Consola{lector: bufio.NewReader(r)}
}

func (c *Consola) Cerrada() bool { return c.cerrada }

// Texto muestra el mensaje y devuelve lo escrito, sin espacios sobrantes.
func (c *Consola) Texto(mensaje string) string {
	fmt.Print(mensaje)
	linea, err := c.lector.ReadString('\n')
	if err != nil {
		c.cerrada = true // la entrada terminó
		if linea == "" {
			return ""
		}
	}
	return strings.TrimSpace(linea)
}

// Entero pide un número y repite la pregunta hasta que sea válido.
func (c *Consola) Entero(mensaje string) int {
	for !c.cerrada {
		n, err := strconv.Atoi(c.Texto(mensaje))
		if err == nil {
			return n
		}
		if !c.cerrada {
			fmt.Println("⚠ Ingrese un número entero válido.")
		}
	}
	return 0
}

// MostrarError imprime cualquier error con un mensaje claro.
func MostrarError(err error) {
	fmt.Println("⚠", err)
}
