# Deploy Roulette

A tool that tells you whether you should deploy right now, based on factors that matter (and some that definitely don't).

## How it works

Each factor contributes a score. Scores are summed starting from a neutral midpoint of 50. The final score maps to a verdict tier.

| Score | Verdict |
|-------|---------|
| ≥ 80  | SHIP IT! |
| ≥ 50  | Fuck it, ship it! |
| ≥ 20  | Maybe not... |
| < 20  | CRITICAL FAILURE - ABSOLUTELY NOT |

### Factors

| Factor | Range | Notes |
|--------|-------|-------|
| Day of week | -50 → +15 | Friday is a war crime |
| Time of day | -30 → +20 | Deploy between 10am–2pm |
| Days since incident | -40 → +10 | Recency matters |
| Mercury retrograde | -20 → 0 | Obviously |
| Cosmic chaos | -15 → +15 | Random. It's roulette. |

## Project structure

```
deploy-roulette/
├── backend/          # Go HTTP API
│   ├── cmd/server/   # Entry point
│   └── internal/
│       ├── factors/  # Individual scorers
│       └── handlers/ # HTTP handlers
├── frontend/         # React + TypeScript UI
│   └── src/
│       ├── components/
│       ├── api.ts
│       ├── types.ts
│       └── App.tsx
└── infra/
    ├── terraform/    # VPC, subnets, security groups, ECR
    └── pulumi/       # ECS cluster, service, ALB
```

## Running locally

**Backend**
```bash
cd backend
go run ./cmd/server/
# API available at http://localhost:8080
```

**Frontend**
```bash
cd frontend
npm install
npm run dev
# UI available at http://localhost:5173
```

**Test the API directly**
```bash
curl "http://localhost:8080/api/verdict?days_since_incident=5"
```

## Tech stack

- **Backend:** Go, standard library only
- **Frontend:** React, TypeScript, Vite, Tailwind CSS v4
- **Infrastructure:** Terraform (networking) + Pulumi TypeScript (app deployment)
- **Cloud:** AWS (ECS Fargate, ALB, ECR, VPC)
