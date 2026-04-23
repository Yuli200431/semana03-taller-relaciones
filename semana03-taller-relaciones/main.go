// =============================================================================
// ARCHIVO DE INICIO — Taller Semana 3, Día B
// Aplicaciones Web II (TDI-601) — Ing. John Cevallos Macías, Mg.
//
// Dominio: Mini-Cafetería Universitaria
//
// Este archivo es el punto de partida para TODOS los estudiantes.
// Es un programa monolítico que funciona correctamente con IDs.
//
// TU MISIÓN HOY:
//   1. Cambiar las relaciones de IDs a structs anidados
//   2. Separar el código en paquetes (internal/cafeteria/)
//   3. Definir una interfaz Repository
//   4. Implementar errores personalizados
//
// Para correr este archivo tal cual:
//   go run main.go
//
// =============================================================================

package main

import (
    "fmt"
    "semana03-taller-relaciones/internal/cafeteria"
)



func main() {
    var repo cafeteria.Repository = cafeteria.NewRepoMemoria()

	// Crear clientes
	repo.GuardarCliente(cafeteria.Cliente{ID: 1, Nombre: "Yuleisi", Carrera: "TI", Saldo: 80.0})
	repo.GuardarCliente(cafeteria.Cliente{ID: 2, Nombre: "Joyce", Carrera: "TI", Saldo: 80.0})

	// Crear productos
	repo.GuardarProducto(cafeteria.Producto{ID: 1, Nombre: "Café", Precio: 1.50, Stock: 10, Categoria: "Bebida"})
	repo.GuardarProducto(cafeteria.Producto{ID: 2, Nombre: "Sándwich", Precio: 1.0, Stock: 17, Categoria: "Comida"})
	repo.GuardarProducto(cafeteria.Producto{ID: 3, Nombre: "Galleta", Precio: 0.50, Stock: 10, Categoria: "Snack"})

	cliente, err := repo.ObtenerClientePorID(1)
    if err != nil {
	fmt.Println("Error:", err)
    } else {
	fmt.Println("Cliente encontrado:", cliente.Nombre)
    }

	_, err = repo.ObtenerClientePorID(101)
	if err != nil {
		fmt.Println("(Esperado) Error al obtener cliente:", err.Error())
	}

	clienteOK, _ := repo.ObtenerClientePorID(1)
    productoOK, _ := repo.ObtenerProductoPorID(1)

    pedido := cafeteria.Pedido{
	ID:       1,
	Cliente:  clienteOK,
	Producto: productoOK,
	Cantidad: 2,
	Total:    productoOK.Precio * 2,
}

   fmt.Println("\nPedido creado:")
   fmt.Println("Cliente:", pedido.Cliente.Nombre)
   fmt.Println("Producto:", pedido.Producto.Nombre)
   fmt.Println("Cantidad:", pedido.Cantidad)
   fmt.Println("Total:", pedido.Total)
}


