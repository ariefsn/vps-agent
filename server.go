package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/ariefsn/vps/apps"
	"github.com/ariefsn/vps/graph"
	"github.com/ariefsn/vps/graph/resolvers"
	"github.com/ariefsn/vps/helper"
	"github.com/ariefsn/vps/logger"
	"github.com/ariefsn/vps/models"
	"github.com/chi-middleware/proxy"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

type ContextKey string

const (
	APP_TOKEN     ContextKey = "app-token"
	APP_TIMESTAMP ContextKey = "app-timestamp"
)

type HeaderKey string

const (
	HEADER_TOKEN     HeaderKey = "APP-TOKEN"
	HEADER_TIMESTAMP HeaderKey = "APP-TIMESTAMP"
)

var mode = ""

func init() {
	err := godotenv.Load()
	if err != nil {
		logger.Warning(err.Error(), models.M{
			"message": ".env file not exists, using environment variables",
			"event":   "godotenv.Load",
		})
	}
	mode = os.Getenv("MODE")
	err = logger.InitLogger(mode)
	if err != nil {
		logger.Fatal(err, models.M{
			"message": "error initializing logger",
			"event":   "logger.InitLogger",
		})
	}
}

func main() {
	SALT := os.Getenv("SALT")
	if SALT == "" {
		log.Fatal("SALT is required")
	}
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	// Check Token, if no token, reject
	r.Use(func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get(string(HEADER_TOKEN))
			timestamp := r.Header.Get(string(HEADER_TIMESTAMP))
			newCtx := context.WithValue(r.Context(), APP_TOKEN, token)
			newCtx = context.WithValue(newCtx, APP_TIMESTAMP, timestamp)
			r = r.WithContext(newCtx)
			h.ServeHTTP(w, r)
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Header().Set("content-type", "application/json")
		m := models.M{
			"success": false,
			"message": "route not found",
		}
		b, _ := json.Marshal(m)
		w.Write(b)
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(405)
		w.Header().Set("content-type", "application/json")
		m := models.M{
			"success": false,
			"message": "method not allowed",
		}
		b, _ := json.Marshal(m)
		w.Write(b)
	})

	corsOpt := cors.Options{
		AllowedOrigins: []string{
			"https://*",
			"http://*",
			"http://localhost:5173",
			"http://localhost:3000",
			os.Getenv("CLIENT_URL"),
		},
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			return true
		},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
			"Accept",
			"Origin",
			"User-Agent",
			"Referrer",
			"Host",
			"X-Requested-With",
			"X-CSRF-Token",
		},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		ExposedHeaders:   []string{"Content-Length", "Link"},
		Debug:            false,
	}

	corsCfg := cors.New(corsOpt)

	r.Use(proxy.ForwardedHeaders())
	r.Use(corsCfg.Handler)

	// https://gist.github.com/rhcarvalho/66130d1252d4a7b1fbaeacfe3687eaf3
	r.Use(middleware.Recoverer)

	// GraphQL Resolvers Config
	vnstat := apps.NewVnstatApp()
	fastfetch := apps.NewFastfetchApp()
	gqlConfig := graph.Config{
		Resolvers: &resolvers.Resolver{
			VnstatApp:    vnstat,
			FastfetchApp: fastfetch,
		},
	}

	gqlConfig.Directives.Protected = func(ctx context.Context, obj interface{}, next graphql.Resolver) (interface{}, error) {
		isDev := mode == "development"
		if isDev {
			return next(ctx)
		}

		token := ctx.Value(APP_TOKEN).(string)
		timestamp := ctx.Value(APP_TIMESTAMP).(string)

		if token == "" || timestamp == "" {
			return nil, errors.New("unauthorized")
		}

		err := helper.VerifyToken(timestamp, token, SALT)
		if err != nil {
			return nil, err
		}

		return next(ctx)
	}

	srv := handler.New(graph.NewExecutableSchema(gqlConfig))
	srv.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		oc := graphql.GetOperationContext(ctx)

		operationName := oc.OperationName

		if operationName == "" {
			operationName = oc.Operation.Name
		}

		logger.Info(fmt.Sprintf("[%s]", strings.ToUpper(string(oc.Operation.Operation))), models.M{
			"operationName": operationName,
			"variables":     oc.Variables,
		})

		return next(ctx)
	})
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		InitFunc: func(ctx context.Context, initPayload transport.InitPayload) (context.Context, *transport.InitPayload, error) {
			token := initPayload.GetString(string(HEADER_TOKEN))
			timestamp := initPayload.GetString(string(HEADER_TIMESTAMP))

			newCtx := context.WithValue(ctx, APP_TOKEN, token)
			newCtx = context.WithValue(newCtx, APP_TIMESTAMP, timestamp)

			return newCtx, &initPayload, nil
		},
	})
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.MultipartForm{
		MaxUploadSize: 10 * 1024 * 1024,
	})
	srv.Use(extension.Introspection{})

	isPlaygroundEnabled := os.Getenv("PLAYGROUND") == "true"
	if isPlaygroundEnabled {
		r.Handle("/graphui", playground.Handler("GraphQL playground", "/graphql"))
	}

	r.Handle("/graphql", srv)

	// Handlers
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("content-type", "application/json")
		res := models.M{
			"status":  true,
			"message": "running",
		}
		body, _ := json.Marshal(res)
		w.Write(body)
	})

	walkFunc := func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
		route = strings.Replace(route, "/*/", "/", -1)
		fmt.Printf("%s %s\n", method, route)
		return nil
	}

	if err := chi.Walk(r, walkFunc); err != nil {
		fmt.Printf("Logging err: %s\n", err.Error())
	}

	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	if host == "" {
		host = "0.0.0.0"
	}
	if port == "" {
		port = "8080"
	}

	log.Printf("connect to http://%s:%s/ for GraphQL playground", host, port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
