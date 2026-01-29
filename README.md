# Prática de Microsserviços com grpc

## Dependências do Projeto
* Docker
* grpcurl


## Como executar o projeto

### Passo 1 - Subir containers com docker

Dentro do diretório microservices, onde fica o arquivo `docker-compose.yaml`, execute:
```
docker-compose up --build -d
```

### Passo 2 - Cadastrar pedidos
Utilizando o grpcurl, execute os seguintes comandos para cadastrar os pedidos:

Pedido 1
```
grpcurl -d '{\"costumer_id\":123,\"order_items\":[{\"product_code\":\"P1\",\"quantity\":10,\"unit_price\":12.0}],\"total_price\":120.0}' -plaintext localhost:3000 Order/Create
```
Pedido 2
```
grpcurl -d '{\"costumer_id\":123,\"order_items\":[{\"product_code\":\"P2\",\"quantity\":40,\"unit_price\":15.0}],\"total_price\":600.0}' -plaintext localhost:3000 Order/Create
```
Pedido 3
```
grpcurl -d '{\"costumer_id\":123,\"order_items\":[{\"product_code\":\"P3\",\"quantity\":30,\"unit_price\":10.0}],\"total_price\":300.0}' -plaintext localhost:3000 Order/Create
```

### Passo 3 - Checar prazo de entrega dos pedidos
Após o cadastro dos pedidos, execute o seguinte comando para obter o retorno do prazo de entrega, checando os logs do banco `order`:
```
docker logs order
```

## Requisito Bônus utilizando Kubernetes
### Não foi implementado

