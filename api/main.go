package main

import (
	"log"
	"net/http"
	"time"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/handler"
)

func main() {
	schema, err := createSchema()
	if err != nil {
		log.Fatal("Failed to create schema:", err)
	}

	h := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	http.Handle("/graphql", corsMiddleware(h))

	log.Println("GraphQL server running on http://localhost:8085/graphql")
	log.Println("GraphiQL UI available at http://localhost:8085/graphql")
	log.Fatal(http.ListenAndServe(":8085", nil))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func createSchema() (graphql.Schema, error) {
	// Define Transaction type
	transactionType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Transaction",
		Fields: graphql.Fields{
			"id": &graphql.Field{
				Type: graphql.String,
			},
			"type": &graphql.Field{
				Type: graphql.String,
			},
			"amount": &graphql.Field{
				Type: graphql.Float,
			},
			"status": &graphql.Field{
				Type: graphql.String,
			},
			"createdAt": &graphql.Field{
				Type: graphql.String,
			},
			"description": &graphql.Field{
				Type: graphql.String,
			},
		},
	})

	// Define Jackpot type
	jackpotType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Jackpot",
		Fields: graphql.Fields{
			"id": &graphql.Field{
				Type: graphql.String,
			},
			"name": &graphql.Field{
				Type: graphql.String,
			},
			"prize": &graphql.Field{
				Type: graphql.Float,
			},
			"drawDate": &graphql.Field{
				Type: graphql.String,
			},
			"isActive": &graphql.Field{
				Type: graphql.Boolean,
			},
			"ticketsCount": &graphql.Field{
				Type: graphql.Int,
			},
		},
	})

	// Define Freebet type
	freebetType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Freebet",
		Fields: graphql.Fields{
			"id": &graphql.Field{
				Type: graphql.String,
			},
			"amount": &graphql.Field{
				Type: graphql.Float,
			},
			"expiresAt": &graphql.Field{
				Type: graphql.String,
			},
			"status": &graphql.Field{
				Type: graphql.String,
			},
			"description": &graphql.Field{
				Type: graphql.String,
			},
		},
	})

	// Define User type
	userType := graphql.NewObject(graphql.ObjectConfig{
		Name: "User",
		Fields: graphql.Fields{
			"id": &graphql.Field{
				Type: graphql.String,
			},
			"mobile": &graphql.Field{
				Type: graphql.String,
			},
			"balance": &graphql.Field{
				Type: graphql.Float,
			},
			"bonus": &graphql.Field{
				Type: graphql.Float,
			},
			"points": &graphql.Field{
				Type: graphql.Int,
			},
			"network": &graphql.Field{
				Type: graphql.String,
			},
			"hasKyc": &graphql.Field{
				Type: graphql.Boolean,
			},
			"recentTransactions": &graphql.Field{
				Type: graphql.NewList(transactionType),
				Args: graphql.FieldConfigArgument{
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 5,
					},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					user := p.Source.(*User)
					limit := 5
					if p.Args["limit"] != nil {
						limit = p.Args["limit"].(int)
					}
					return getRecentTransactions(user.ID, limit), nil
				},
			},
			"activeJackpots": &graphql.Field{
				Type: graphql.NewList(jackpotType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					user := p.Source.(*User)
					return getActiveJackpots(user.ID), nil
				},
			},
			"freebets": &graphql.Field{
				Type: graphql.NewList(freebetType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					user := p.Source.(*User)
					return getFreebets(user.ID), nil
				},
			},
		},
	})

	// Root query
	rootQuery := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"account": &graphql.Field{
				Type: userType,
				Args: graphql.FieldConfigArgument{
					"userId": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"fields": &graphql.ArgumentConfig{
						Type:        graphql.NewList(graphql.String),
						Description: "Specific fields to fetch (e.g., ['balance', 'bonus'])",
					},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					userId := p.Args["userId"].(string)
					return getUserAccount(userId), nil
				},
			},
		},
	})

	return graphql.NewSchema(graphql.SchemaConfig{
		Query: rootQuery,
	})
}

// Data models
type User struct {
	ID      string
	Mobile  string
	Balance float64
	Bonus   float64
	Points  int
	Network string
	HasKyc  bool
}

type Transaction struct {
	ID          string
	Type        string
	Amount      float64
	Status      string
	CreatedAt   string
	Description string
}

type Jackpot struct {
	ID           string
	Name         string
	Prize        float64
	DrawDate     string
	IsActive     bool
	TicketsCount int
}

type Freebet struct {
	ID          string
	Amount      float64
	ExpiresAt   string
	Status      string
	Description string
}

// Dummy data generators
func getUserAccount(userId string) *User {
	return &User{
		ID:      userId,
		Mobile:  "+254712345678",
		Balance: 1250.50,
		Bonus:   50.00,
		Points:  1250,
		Network: "Safaricom",
		HasKyc:  true,
	}
}

func getRecentTransactions(userId string, limit int) []*Transaction {
	transactions := []*Transaction{
		{
			ID:          "txn_001",
			Type:        "DEPOSIT",
			Amount:      500.00,
			Status:      "COMPLETED",
			CreatedAt:   time.Now().Add(-2 * time.Hour).Format(time.RFC3339),
			Description: "M-Pesa Deposit",
		},
		{
			ID:          "txn_002",
			Type:        "BET",
			Amount:      -25.00,
			Status:      "COMPLETED",
			CreatedAt:   time.Now().Add(-5 * time.Hour).Format(time.RFC3339),
			Description: "Premier League Bet",
		},
		{
			ID:          "txn_003",
			Type:        "WITHDRAWAL",
			Amount:      -200.00,
			Status:      "PENDING",
			CreatedAt:   time.Now().Add(-1 * 24 * time.Hour).Format(time.RFC3339),
			Description: "M-Pesa Withdrawal",
		},
		{
			ID:          "txn_004",
			Type:        "BONUS",
			Amount:      50.00,
			Status:      "COMPLETED",
			CreatedAt:   time.Now().Add(-2 * 24 * time.Hour).Format(time.RFC3339),
			Description: "Welcome Bonus",
		},
		{
			ID:          "txn_005",
			Type:        "BET",
			Amount:      -10.00,
			Status:      "COMPLETED",
			CreatedAt:   time.Now().Add(-3 * 24 * time.Hour).Format(time.RFC3339),
			Description: "Jackpot Ticket",
		},
	}

	if limit < len(transactions) {
		return transactions[:limit]
	}
	return transactions
}

func getActiveJackpots(userId string) []*Jackpot {
	return []*Jackpot{
		{
			ID:           "jp_001",
			Name:         "Grand Jackpot",
			Prize:        5000000.00,
			DrawDate:     time.Now().Add(2 * 24 * time.Hour).Format(time.RFC3339),
			IsActive:     true,
			TicketsCount: 3,
		},
		{
			ID:           "jp_002",
			Name:         "Midweek Jackpot",
			Prize:        2000000.00,
			DrawDate:     time.Now().Add(1 * 24 * time.Hour).Format(time.RFC3339),
			IsActive:     true,
			TicketsCount: 2,
		},
		{
			ID:           "jp_003",
			Name:         "Must Be Won Jackpot",
			Prize:        1000000.00,
			DrawDate:     time.Now().Add(3 * 24 * time.Hour).Format(time.RFC3339),
			IsActive:     true,
			TicketsCount: 1,
		},
	}
}

func getFreebets(userId string) []*Freebet {
	return []*Freebet{
		{
			ID:          "fb_001",
			Amount:      25.00,
			ExpiresAt:   time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
			Status:      "ACTIVE",
			Description: "Welcome Freebet",
		},
		{
			ID:          "fb_002",
			Amount:      10.00,
			ExpiresAt:   time.Now().Add(2 * 24 * time.Hour).Format(time.RFC3339),
			Status:      "ACTIVE",
			Description: "Promotional Freebet",
		},
	}
}
