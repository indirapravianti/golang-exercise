package delivery

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/indirapravianti/config"
	"github.com/indirapravianti/delivery/controller"
	"github.com/indirapravianti/delivery/controller/middleware"
	"github.com/indirapravianti/manager"
	"github.com/sirupsen/logrus"
)

type Server struct {
	ucManager manager.UseCaseManager
	engine    *gin.Engine
	host      string
	log       *logrus.Logger
	infra     manager.InfraManager
}

func (s *Server) initController() {
	// add middleware
	s.engine.Use(middleware.LogRequestMiddleware(s.log))
	// all controllers
	controller.NewFarmerController(s.engine, s.ucManager.FarmerUseCase())
	controller.NewFertilizerController(s.engine, s.ucManager.FertilizerUseCase(), s.ucManager.FertilizerPricesUseCase())
	controller.NewPlantController(s.engine, s.ucManager.PlantUseCase())
	controller.NewBillController(s.engine, s.ucManager.BillUseCase())
	controller.NewBillDetailsController(s.engine, s.ucManager.BillDetailsUseCase())
	controller.NewFertilizerPricesController(s.engine, s.ucManager.FertilizerPricesUseCase())
	controller.NewMigrationController(s.engine, s.infra)
}

func (s *Server) Run() {
	s.initController()
	err := s.engine.Run(s.host)
	if err != nil {
		fmt.Errorf("Failed to run server: %s", err)
	}
}

func NewServer() *Server {
	cfg, err := config.NewConfig()
	if err != nil {
		fmt.Errorf("Failed to serve config: %s", err)
	}

	infra, err := manager.NewInfraManager(cfg)
	repo := manager.NewRepositoryManager(infra)
	uc := manager.NewUseCaseManager(repo)
	if err != nil {
		fmt.Errorf("Failed to connect: %s", err)
	}
	r := gin.Default()
	host := fmt.Sprintf("%s:%s", cfg.ApiHost, cfg.ApiPort)
	return &Server{
		ucManager: uc,
		engine:    r,
		host:      host,
		log:       infra.Log(),
		infra:     infra,
	}
}
