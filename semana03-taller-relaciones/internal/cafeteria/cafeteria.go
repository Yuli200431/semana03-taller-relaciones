package cafeteria 
import (
	"errors"
)

var (
	ErrClienteNoEncontrado = errors.New("cliente no encontrado")
	ErrProductoNoEncontrado = errors.New("producto no encontrado")
	ErrStockInsuficiente = errors.New("stock insuficiente")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
)

type Cliente struct {
	ID      int
	Nombre  string
	Carrera string
	Saldo   float64
}

type Producto struct {
	ID        int
	Nombre    string
	Precio    float64
	Stock     int
	Categoria string
}

type Pedido struct {
	ID       int
	Cliente  Cliente
	Producto Producto
	Cantidad int
	Total    float64
}

type Repository interface {
	GuardarCliente(cliente Cliente) error
	ObtenerClientePorID(id int) (Cliente, error)
	ListarClientes() []Cliente

	GuardarProducto(producto Producto) error
	ObtenerProductoPorID(id int) (Producto, error)
	ListarProductos() []Producto


}

type RepoMemoria struct {
	clientes []Cliente
	productos []Producto
	pedidos   []Pedido
}

func NewRepoMemoria () *RepoMemoria{
	return &RepoMemoria{
		clientes: []Cliente{},
		productos: []Producto{},
		pedidos:   []Pedido{},
	}
}

func (r *RepoMemoria) GuardarCliente(cliente Cliente) error {
	r.clientes = append(r.clientes, cliente)
	return nil
}
func (r *RepoMemoria) ObtenerClientePorID(id int) (Cliente, error) {
	for _, c := range r.clientes {
		if c.ID == id {	
			return c, nil
		}
	}
	return Cliente{}, ErrClienteNoEncontrado
}
func (r *RepoMemoria) ListarClientes() []Cliente {
	return r.clientes
}
func (r *RepoMemoria) GuardarProducto(producto Producto) error {
	r.productos = append(r.productos, producto)
	return nil
}	
func (r *RepoMemoria) ObtenerProductoPorID(id int) (Producto, error) {
	for _, p := range r.productos {
		if p.ID == id {	
			return p, nil
		}
	}
	return Producto{}, ErrProductoNoEncontrado
}
func (r *RepoMemoria) ListarProductos() []Producto {
	return r.productos
}
var _ Repository = (*RepoMemoria)(nil)