# Order Quoter

API serverless de practica para cotizar pedidos. Calcula subtotal, descuento por cupon, IVA y envio. No guarda datos: el catalogo y los cupones son fijos en memoria.

**Stack:** Go, AWS Lambda, API Gateway (HTTP API) y Terraform.

## Endpoints

| Método | Ruta                    | Lambda        | Descripción                               |
| ------ | ----------------------- | ------------- | ----------------------------------------- |
| GET    | `/health`               | `health`      | Verifica que la API responde              |
| GET    | `/products`             | `list`        | Lista el catálogo (`?category=` opcional) |
| GET    | `/products/{productId}` | `get-product` | Consulta un producto                      |
| POST   | `/quotes`               | `quote`       | Calcula una cotización                    |

Los contratos completos (JSON de request y response, errores y reglas de cálculo) están en [docs/01-api-gateway-lambda.md](docs/01-api-gateway-lambda.md).

## Requisitos

- Go (la versión de `go.mod`)
- Terraform
- AWS CLI con credenciales configuradas
- Una cuenta de AWS

## Uso

**1. Compilar y empaquetar las Lambdas**

```bash
make build
```

Genera un zip por función en `dist/`.

**2. Desplegar**

```bash
cd infra/terraform
terraform init
terraform apply -var-file="envs/dev.tfvars"
```

Al terminar, Terraform muestra `api_url` y `health_url`.
