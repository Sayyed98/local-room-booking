package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/local-room-booking/room-service/internal/auth"
	"github.com/local-room-booking/room-service/internal/config"
	"github.com/local-room-booking/room-service/internal/domain"
	"github.com/local-room-booking/room-service/internal/repository"
	"github.com/local-room-booking/room-service/internal/service"
)

const claimsContextKey = "claims"

type Server struct {
	engine *gin.Engine
	config config.Config
	rooms  *service.RoomService
	auth   *auth.Manager
}

func New(cfg config.Config, rooms *service.RoomService, authManager *auth.Manager) *Server {
	engine := gin.New()
	engine.Use(cors(), gin.Logger(), gin.Recovery())

	server := &Server{engine: engine, config: cfg, rooms: rooms, auth: authManager}
	server.registerRoutes()

	return server
}

func (s *Server) registerRoutes() {
	s.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "room-service",
			"status":  "ok",
		})
	})
	if s.rooms == nil || s.auth == nil {
		return
	}

	public := s.engine.Group("/api/v1")
	public.GET("/rooms", s.searchRooms)
	public.GET("/rooms/:roomID", s.getRoom)

	owner := s.engine.Group("/api/v1")
	owner.Use(s.authenticate(), requireRole("owner", "admin"))
	owner.POST("/properties", s.createProperty)
	owner.GET("/properties/mine", s.listMyProperties)
	owner.POST("/properties/:propertyID/rooms", s.createRoom)
}

func (s *Server) Run() error {
	return s.engine.Run(":" + s.config.Port)
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func (s *Server) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			return
		}
		claims, err := s.auth.ParseAccessToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid access token"})
			return
		}
		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func requireRole(required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := c.MustGet(claimsContextKey).(*auth.Claims)
		for _, current := range claims.Roles {
			for _, role := range required {
				if current == role {
					c.Next()
					return
				}
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
	}
}

func (s *Server) createProperty(c *gin.Context) {
	var input domain.CreatePropertyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	claims := c.MustGet(claimsContextKey).(*auth.Claims)
	property, err := s.rooms.CreateProperty(c.Request.Context(), claims.Subject, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create property"})
		return
	}
	c.JSON(http.StatusCreated, property)
}

func (s *Server) listMyProperties(c *gin.Context) {
	claims := c.MustGet(claimsContextKey).(*auth.Claims)
	properties, err := s.rooms.ListOwnerProperties(c.Request.Context(), claims.Subject)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list properties"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"properties": properties})
}

func (s *Server) createRoom(c *gin.Context) {
	var input domain.CreateRoomInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	claims := c.MustGet(claimsContextKey).(*auth.Claims)
	room, err := s.rooms.CreateRoom(c.Request.Context(), c.Param("propertyID"), claims.Subject, input)
	if err == repository.ErrForbidden {
		c.JSON(http.StatusForbidden, gin.H{"error": "property is not owned by this user"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create room"})
		return
	}
	c.JSON(http.StatusCreated, room)
}

func (s *Server) getRoom(c *gin.Context) {
	room, err := s.rooms.GetRoom(c.Request.Context(), c.Param("roomID"))
	if err == repository.ErrNotFound {
		c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get room"})
		return
	}
	c.JSON(http.StatusOK, room)
}

func (s *Server) searchRooms(c *gin.Context) {
	filter := domain.SearchFilter{City: c.Query("city"), Guests: queryInt(c, "guests"), Page: queryInt(c, "page"), PageSize: queryInt(c, "page_size")}
	rooms, err := s.rooms.SearchRooms(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not search rooms"})
		return
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	c.JSON(http.StatusOK, gin.H{"rooms": rooms, "page": page})
}

func queryInt(c *gin.Context, name string) int {
	value, _ := strconv.Atoi(c.Query(name))
	return value
}
