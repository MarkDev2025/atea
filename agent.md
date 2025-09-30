# Agent @ea

## Objectif

Créer une mini-plateforme nommée **@ea**, qui illustre deux volets du métier d'applications broadcast :

1. **Commercialisation** : un e-shop permettant d’acheter un codec ou une option.
2. **Exploitation** : un dashboard de monitoring permettant de superviser le codec acheté et d’envoyer des commandes simples.

## Stack technique

- **Frontend** : Vue.js (e-shop + dashboard).
- **Backend** : Node.js + Express.

  - Fournir les APIs `/products`, `/checkout`, `/devices/:id/status`, `/devices/:id/command`.
  - Documenter l’API avec Swagger (via swagger-ui-express).

- **Microservice** : Go.

  - Simuler un codec (renvoyer un status JSON, accepter une commande).

- **Infrastructure** : Docker + docker-compose pour orchestrer les 3 services.

## Structure attendue

```
@ea/
├── frontend/         # Vue.js
│   ├── src/
│   └── Dockerfile
├── backend/          # Node.js + Swagger
│   ├── src/
│   ├── swagger.yaml
│   └── Dockerfile
├── codec-service/    # Go microservice
│   ├── main.go
│   └── Dockerfile
├── docker-compose.yml
└── README.md
```

## Bonnes pratiques

- Le backend doit exposer Swagger UI sur `/api-docs`.
- Le frontend doit avoir deux pages principales : `/shop` (e-shop) et `/dashboard` (monitoring).
- Le microservice Go doit proposer au moins deux routes : `/status` et `/command`.
- Fournir un `README.md` clair avec instructions pour lancer le projet en Docker.

## Résultat attendu

Un dépôt GitHub fonctionnel, avec :

- Lancement rapide via `docker-compose up --build`.
- Front accessible sur [http://localhost:8080](http://localhost:8080)
- API/Swagger accessible sur [http://localhost:3000/api-docs](http://localhost:3000/api-docs)
- Logs accessibles avec `docker-compose logs -f`
