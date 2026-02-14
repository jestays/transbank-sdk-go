![Gopher Pay](https://plvvvfsabjjcaadqfygn.supabase.co/storage/v1/object/public/assets/banner-gopher-pay.png)

![Go](https://github.com/jestays/transbank-sdk-go/actions/workflows/go.yml/badge.svg?branch=main)
![Go Version](https://img.shields.io/github/go-mod/go-version/jestays/transbank-sdk-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/jestays/transbank-sdk-go.svg)](https://pkg.go.dev/github.com/jestays/transbank-sdk-go)
![License](https://img.shields.io/github/license/jestays/transbank-sdk-go)
    
SDK no oficial de Webpay Plus para Go. Permite crear, confirmar, consultar estado y reembolsar transacciones usando la API de Transbank.

## Estado

- Soporta Webpay Plus (transacciones).

## Requisitos

- Go 1.21+

## Instalacion

```bash
go get github.com/jestays/transbank-sdk-go
```

## Quickstart

```go
package main

import (
    "context"
    "fmt"

    "github.com/jestays/transbank-sdk-go/webpay/webpayplus"
)

func main() {
    ctx := context.Background()

    tx := webpayplus.TransactionBuilder.BuildForIntegration(
        webpayplus.DefaultCommerceCode,
        webpayplus.DefaultAPIKey,
    )

    createResp, err := tx.Create(
        ctx,
        "order-123",
        "session-123",
        10000,
        "https://your-site.com/webpay/return",
    )
    if err != nil {
        panic(err)
    }

    fmt.Printf("Redirect user to: %s?token_ws=%s\n", createResp.URL, createResp.Token)
}
```

Nota: `webpayplus.DefaultCommerceCode` y `webpayplus.DefaultAPIKey` son credenciales de integracion.

Ejecuta el ejemplo completo:

```bash
go run ./examples/webpayplus
```

## Configuracion

**Builder para entornos**

```go
tx := webpayplus.TransactionBuilder.BuildForIntegration(commerceCode, apiKey)
// o
tx := webpayplus.TransactionBuilder.BuildForProduction(commerceCode, apiKey)
```

**Opciones personalizadas**

```go
import (
    "time"

    "github.com/jestays/transbank-sdk-go/common"
    "github.com/jestays/transbank-sdk-go/webpay/webpayplus"
)

opts := common.NewWebpayOptions(commerceCode, apiKey, common.Integration).
    WithTimeout(60 * time.Second)

tx := webpayplus.NewTransaction(opts)
```

## Flujo basico

1. `Create` para obtener `token` y `URL`.
2. Redirigir al usuario a `URL?token_ws=...`.
3. Al retornar, `Commit` con el token.
4. Opcional: `Status` y `Refund`.

## Manejo de errores

Se exponen tipos de error especificos por operacion para inspeccion con `errors.As`:

- `*common.TransactionCreateError`
- `*common.TransactionCommitError`
- `*common.TransactionStatusError`
- `*common.TransactionRefundError`

## Documentacion oficial

- https://www.transbankdevelopers.cl/
- https://www.transbankdevelopers.cl/documentacion/como_empezar#tarjetas-de-prueba

## Contributing

PRs y issues son bienvenidos.
