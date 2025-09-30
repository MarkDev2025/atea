# @ea – Mini-plateforme e-shop & monitoring

## 🚀 Description

**@ea** est une mini-plateforme démonstrative qui illustre deux volets du métier d'applications broadcast :

1. **Commercialisation** : un e-shop permettant d’acheter un codec ou une option.
2. **Exploitation** : un dashboard de monitoring permettant de superviser le codec acheté et d’envoyer des commandes simples.

Le projet est conçu pour être déployé rapidement via **Docker Compose**, et reflète une architecture multi-services (Vue, Node, Go).

---

## 🛠️ Stack technique

- **Frontend** : Vue.js (e-shop + dashboard).
- **Backend** : Node.js + Express.

  - Fournit les APIs `/products`, `/checkout`, `/devices/:id/status`, `/devices/:id/command`.
  - Documenté avec Swagger (swagger-ui-express).

- **Microservice** : Go.

  - Simule un codec (retourne un status JSON, accepte une commande).

- **Infrastructure** : Docker + docker-compose.

---

## 📂 Structure du projet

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

---

## ▶️ Installation & lancement

1. Cloner le dépôt :

   ```bash
   git clone https://github.com/MarkDev2025/atea.git
   cd atea
   ```

2. Lancer avec Docker Compose :

   ```bash
   docker-compose up --build
   ```

3. Accéder aux services :

   - **Frontend** : [http://localhost:8080](http://localhost:8080)
   - **API + Swagger** : [http://localhost:3000/api-docs](http://localhost:3000/api-docs)
   - **Codec service** : [http://localhost:4000/status](http://localhost:4000/status)
   - **Logs** :

     ```bash
     docker-compose logs -f
     ```

---

## 🧩 Services

- **frontend** : Application Vue.js servie par Nginx, accessible en HTTP sur le port 8080.
- **backend** : API Node.js/Express (port 3000) exposant Swagger UI sur `/api-docs` et une route de santé `/health`.
- **codec-service** : Microservice Go simulant un codec et exposant `/status` et `/command` sur le port 4000.

---

## 📋 Bonnes pratiques

- Le backend expose Swagger UI sur `/api-docs`.
- Le frontend contient deux pages : `/shop` (e-shop) et `/dashboard` (monitoring).
- Le microservice Go expose au minimum deux routes : `/status` et `/command`.

---

## 🎯 Objectif de la démo

Ce projet démontre à la fois :

- La capacité à construire un **e-shop** prêt à l’emploi.
- La compréhension des besoins **métiers d'applications broadcast** : pilotage et supervision des codecs après achat.
- Les **bonnes pratiques techniques** : architecture claire, API documentée, déploiement Dockerisé.
