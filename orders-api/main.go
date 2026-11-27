package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Pedido struct {
	ID         int    `json:"id"`
	UsuarioID  int    `json:"usuario_id"`
	ProductoID int    `json:"producto_id"`
	Cantidad   int    `json:"cantidad"`
	Estado     string `json:"estado"`
	Fecha      string `json:"fecha"`
}

func responder(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}

func mensaje(w http.ResponseWriter, codigo int, texto string) {
	responder(w, codigo, map[string]string{"mensaje": texto})
}

func inicio(w http.ResponseWriter, r *http.Request) {
	responder(w, 200, map[string]string{"api": "Orders API", "estado": "OK"})
}

func crear(w http.ResponseWriter, r *http.Request) {
	var p Pedido
	if json.NewDecoder(r.Body).Decode(&p) != nil || p.UsuarioID <= 0 || p.ProductoID <= 0 || p.Cantidad <= 0 {
		mensaje(w, 400, "Datos del pedido invalidos")
		return
	}
	resultado, err := db.Exec("INSERT INTO orders (usuario_id, producto_id, cantidad) VALUES (?, ?, ?)", p.UsuarioID, p.ProductoID, p.Cantidad)
	if err != nil {
		mensaje(w, 500, "Error al crear pedido")
		return
	}
	id, _ := resultado.LastInsertId()
	responder(w, 201, map[string]any{"id": id, "estado": "pendiente"})
}

func listar(w http.ResponseWriter, r *http.Request) {
	filas, err := db.Query("SELECT id, usuario_id, producto_id, cantidad, estado, fecha FROM orders")
	if err != nil {
		mensaje(w, 500, "Error al consultar pedidos")
		return
	}
	defer filas.Close()
	pedidos := []Pedido{}
	for filas.Next() {
		var p Pedido
		if err := filas.Scan(&p.ID, &p.UsuarioID, &p.ProductoID, &p.Cantidad, &p.Estado, &p.Fecha); err != nil {
			mensaje(w, 500, "Error al leer pedido")
			return
		}
		pedidos = append(pedidos, p)
	}
	if filas.Err() != nil {
		mensaje(w, 500, "Error al leer pedidos")
		return
	}
	responder(w, 200, pedidos)
}

func consultar(w http.ResponseWriter, r *http.Request) {
	var p Pedido
	err := db.QueryRow("SELECT id, usuario_id, producto_id, cantidad, estado, fecha FROM orders WHERE id = ?", r.PathValue("id")).Scan(&p.ID, &p.UsuarioID, &p.ProductoID, &p.Cantidad, &p.Estado, &p.Fecha)
	if err == sql.ErrNoRows {
		mensaje(w, 404, "Pedido no encontrado")
		return
	}
	if err != nil {
		mensaje(w, 500, "Error al consultar pedido")
		return
	}
	responder(w, 200, p)
}

func actualizar(w http.ResponseWriter, r *http.Request) {
	var p Pedido
	if json.NewDecoder(r.Body).Decode(&p) != nil || p.Estado == "" {
		mensaje(w, 400, "Ingrese un estado")
		return
	}
	resultado, err := db.Exec("UPDATE orders SET estado = ? WHERE id = ?", p.Estado, r.PathValue("id"))
	if err != nil {
		mensaje(w, 500, "Error al actualizar pedido")
		return
	}
	cantidad, _ := resultado.RowsAffected()
	if cantidad == 0 {
		mensaje(w, 404, "Pedido no encontrado")
		return
	}
	mensaje(w, 200, "Estado actualizado")
}

func eliminar(w http.ResponseWriter, r *http.Request) {
	resultado, err := db.Exec("DELETE FROM orders WHERE id = ?", r.PathValue("id"))
	if err != nil {
		mensaje(w, 500, "Error al eliminar pedido")
		return
	}
	cantidad, _ := resultado.RowsAffected()
	if cantidad == 0 {
		mensaje(w, 404, "Pedido no encontrado")
		return
	}
	mensaje(w, 200, "Pedido eliminado")
}

func main() {
	ruta := os.Getenv("DB_PATH")
	if ruta == "" {
		ruta = "orders.db"
	}
	var err error
	db, err = sql.Open("sqlite3", ruta)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS orders (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        usuario_id INTEGER NOT NULL,
        producto_id INTEGER NOT NULL,
        cantidad INTEGER NOT NULL,
        estado TEXT NOT NULL DEFAULT 'pendiente',
        fecha TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
    )`)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", inicio)
	mux.HandleFunc("POST /orders", crear)
	mux.HandleFunc("GET /orders", listar)
	mux.HandleFunc("GET /orders/{id}", consultar)
	mux.HandleFunc("PUT /orders/{id}", actualizar)
	mux.HandleFunc("DELETE /orders/{id}", eliminar)
	log.Println("Orders API en puerto 8002")
	log.Fatal(http.ListenAndServe(":8002", mux))
}
