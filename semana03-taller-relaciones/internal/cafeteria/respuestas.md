1. ¿Tuviste que poner Cliente, Producto y Pedido en el mismo paquete? ¿Por qué sí o por qué no?
Si, todos ellos tienen que ir juntos son los structs. Todos ellos deben ir en el paquete de cafetería.
2. ¿Qué problema aparecería si intentaras separar Producto en un paquete aparte cuando Pedido lo tiene anidado?
Saldría error al momento de importar. Debido a que Producto está anidado a Pedido y este lo necesita.
3. Comparando con el Día A (donde usamos IDs): ¿qué ventaja tiene el modelo con IDs para organizar el código en paquetes? Con el ID solo nos muestra el ID, en cambio con el paquete podemos ver toda la información