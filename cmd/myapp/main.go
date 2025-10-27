package main

import (
    "context"
    "log"

    "github.com/gofiber/fiber/v2"

    httpadapter "myapp/internal/adapters/httpadapter"
    "myapp/internal/application"
    "myapp/internal/ports"
    pg "myapp/internal/adapters/db/prisma/client"
    dbrepo "myapp/internal/adapters/db"
)

func main() {
    ctx := context.Background()

    // Prisma Client
    client := pg.NewClient()
    // TODO: manage connection lifecycle (connect/disconnect, pooling, health checks)
    if err := client.Connect(); err != nil {
        log.Fatalf("prisma connect error: %v", err)
    }
    defer func() { _ = client.Disconnect() }()

    var repo ports.ClaimRepository = dbrepo.NewClaimRepositoryPrisma(client)
    svc := application.NewClaimService(repo)

    app := fiber.New()
    handler := httpadapter.NewFiberHandler(svc)
    handler.RegisterRoutes(app)

    log.Println("listening on :8080")
    if err := app.Listen(":8080"); err != nil {
        log.Fatal(err)
    }

    // Prevent compiler from optimizing out ctx in minimal example
    _ = ctx
}
