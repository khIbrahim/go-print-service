package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/khIbrahim/go-print-service/internal/printer"
)

func ListPrinters(c *gin.Context, service *printer.PrintService) {
	printers := service.ListPrinters()

	response := make([]gin.H, 0, len(printers))
	for _, p := range printers {
		available := service.IsPrinterAvailable(p.Name)

		response = append(response, gin.H{
			"name":      p.Name,
			"ip":        p.IP,
			"port":      p.Port,
			"is_active": p.IsActive,
			"available": available,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"count":    len(printers),
		"printers": response,
	})
}

func GetPrinter(c *gin.Context, service *printer.PrintService) {
	name := c.Param("name")

	_printer, err := service.GetPrinter(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Imprimante non trouvée",
		})
		return
	}

	available := service.IsPrinterAvailable(name)

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"printer":   _printer,
		"available": available,
	})
}

func GetPrinterStatus(c *gin.Context, service *printer.PrintService) {
	name := c.Param("name")

	_, err := service.GetPrinter(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Imprimante non trouvée",
		})
		return
	}

	available := service.IsPrinterAvailable(name)
	status := "offline"
	if available {
		status = "online"
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"name":    name,
		"status":  status,
	})
}

func TestPrinter(c *gin.Context, service *printer.PrintService) {
	name := c.Param("name")

	_, err := service.GetPrinter(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Imprimante non trouvée",
		})
		return
	}

	if !service.IsPrinterAvailable(name) {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Imprimante non disponible",
		})
		return
	}

	testData := service.GenerateTestTicket()

	if err := service.Print(name, testData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Échec de l'impression: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Ticket de test envoyé à " + name,
	})
}

func SyncPrinters(c *gin.Context, service *printer.PrintService) {
	count, err := service.SyncFromAPI()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Échec de la synchronisation: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Imprimantes synchronisées",
		"count":   count,
	})
}
