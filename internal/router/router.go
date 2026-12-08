package router

import (
	"net/http"
	"project/internal/api"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	dav := api.NewCloudDAVService()
	for _, method := range []string{"OPTIONS", "GET", "HEAD", "PROPFIND", "PROPPATCH", "MKCOL", "PUT", "DELETE", "COPY", "MOVE", "LOCK", "UNLOCK"} {
		r.Handle(method, "/dav", dav.Serve)
		r.Handle(method, "/dav/*path", dav.Serve)
	}
	r.GET("/document-fonts/:name", api.ConstructionFont)
	r.Static("/static", "./web/static")
	r.GET("/manifest.webmanifest", func(c *gin.Context) {
		c.Header("Content-Type", "application/manifest+json")
		c.File("./web/static/manifest.webmanifest")
	})
	r.HEAD("/manifest.webmanifest", func(c *gin.Context) {
		c.Header("Content-Type", "application/manifest+json")
		c.Status(http.StatusOK)
	})
	r.GET("/sw.js", func(c *gin.Context) {
		c.Header("Service-Worker-Allowed", "/")
		c.Header("Cache-Control", "no-cache")
		c.File("./web/static/sw.js")
	})
	r.HEAD("/sw.js", func(c *gin.Context) {
		c.Header("Service-Worker-Allowed", "/")
		c.Header("Cache-Control", "no-cache")
		c.Status(http.StatusOK)
	})
	r.NoRoute(api.NotFoundPage)

	r.GET("/login", api.LoginPage)
	r.POST("/login", api.Login)
	r.GET("/logout", api.Logout)
	r.GET("/s/:token", api.SharedCloudPage)
	r.GET("/s/:token/file/:id", api.SharedCloudFile)
	r.HEAD("/s/:token/file/:id", api.SharedCloudFile)
	r.POST("/s/:token/archive", api.SharedCloudArchive)
	r.GET("/s/:token/archive/:archiveID", api.DownloadSharedCloudArchive)

	authRequired := r.Group("/")
	authRequired.Use(api.AuthRequired(), api.CSRFMiddleware())
	{
		authRequired.GET("/dashboard", api.DashboardPage)

		authRequired.GET("/workers", api.WorkersPage)
		authRequired.GET("/worker/:id", api.WorkerProfilePage)
		authRequired.GET("/workers/new", api.AddWorkerPage)
		authRequired.POST("/workers/new", api.CreateWorker)
		authRequired.GET("/workers/edit/:id", api.EditWorkerPage)
		authRequired.POST("/workers/edit/:id", api.UpdateWorker)
		authRequired.POST("/workers/delete/:id", api.DeleteWorker)

		authRequired.GET("/objects", api.ObjectsPage)
		authRequired.GET("/object/:id", api.ObjectProfilePage)
		authRequired.GET("/object/:id/documents", api.ConstructionDocuments)
		authRequired.POST("/object/:id/documents", api.SaveConstructionDocument)
		authRequired.GET("/object/:id/documents/sources", api.ConstructionSources)
		authRequired.POST("/object/:id/documents/assignments", api.ConstructionJournalAssignments)
		authRequired.GET("/object/:id/documents/cities", api.ConstructionCities)
		authRequired.GET("/object/:id/documents/weather", api.ConstructionWeather)
		authRequired.GET("/object/:id/documents/:documentID", api.ConstructionDocument)
		authRequired.GET("/object/:id/documents/:documentID/pdf", api.ConstructionDocumentPDF)
		authRequired.GET("/object/:id/photos", api.ObjectPhotos)
		authRequired.POST("/object/:id/photos", api.UploadObjectPhoto)
		authRequired.GET("/object/:id/photos/:photoID/image", api.ObjectPhotoImage)
		authRequired.POST("/object/:id/photos/:photoID/:action", api.EditObjectPhoto)
		authRequired.GET("/object/:id/inventory", api.ObjectInventory)
		authRequired.POST("/object/:id/inventory", api.MutateObjectInventory)
		authRequired.POST("/object/:id/inventory/:itemID/:action", api.MutateObjectInventory)
		authRequired.GET("/objects/new", api.AddObjectPage)
		authRequired.POST("/objects/new", api.CreateObject)
		authRequired.GET("/objects/edit/:id", api.EditObjectPage)
		authRequired.POST("/objects/edit/:id", api.UpdateObject)
		authRequired.POST("/objects/delete/:id", api.DeleteObject)

		// Schedule (назначения)
		authRequired.GET("/schedule", api.SchedulePage)
		authRequired.GET("/schedule/", api.SchedulePage)
		authRequired.GET("/schedule/new", api.AddSchedulePage)
		authRequired.GET("/schedule/availability", api.ScheduleAvailability)
		authRequired.GET("/timesheets/new", api.AddSchedulePage)
		authRequired.POST("/schedule/new", api.CreateScheduleEntry)
		authRequired.POST("/timesheets/new", api.CreateScheduleEntry)
		authRequired.GET("/schedule/edit/:id", api.EditSchedulePage)
		authRequired.GET("/timesheets/edit/:id", api.EditSchedulePage)
		authRequired.POST("/schedule/edit/:id", api.UpdateScheduleEntry)
		authRequired.POST("/timesheets/edit/:id", api.UpdateScheduleEntry)
		authRequired.POST("/schedule/delete/:id", api.DeleteScheduleEntry)
		authRequired.POST("/timesheets/delete/:id", api.DeleteScheduleEntry)

		// Timesheet matrix (табель)
		authRequired.GET("/timesheets", api.TimesheetsPage)
		authRequired.GET("/timesheets/", api.TimesheetsPage)
		authRequired.GET("/timesheets/export", api.ExportTimesheetsExcel)
		authRequired.GET("/timesheet", api.TimesheetsPage)
		authRequired.GET("/timesheet/", api.TimesheetsPage)
		authRequired.GET("/tabel", api.TimesheetsPage)
		authRequired.GET("/tabel/", api.TimesheetsPage)

		authRequired.GET("/profile", api.ProfilePage)
		authRequired.POST("/profile", api.UpdateProfile)
		authRequired.GET("/profile/menu", api.MenuPreferencesPage)
		authRequired.POST("/profile/menu", api.UpdateMenuPreferences)
		authRequired.GET("/improvements", api.ImprovementsPage)
		authRequired.POST("/improvements/new", api.CreateImprovement)
		authRequired.POST("/improvements/complete/:id", api.CompleteImprovement)

		authRequired.GET("/vehicles", api.VehiclesPage)
		authRequired.GET("/vehicles/:id", api.VehiclePage)
		authRequired.GET("/vehicles/:id/records/new", api.NewVehicleRecordPage)
		authRequired.POST("/vehicles/new", api.CreateVehicle)
		authRequired.POST("/vehicles/:id/assign-self", api.AssignVehicleToSelf)
		authRequired.POST("/vehicles/:id/assign", api.AssignVehicle)
		authRequired.POST("/vehicles/:id/unassign", api.UnassignVehicle)
		authRequired.POST("/vehicles/:id/records", api.CreateVehicleRecord)
		authRequired.POST("/vehicles/:id/records/:recordID/delete", api.DeleteVehicleRecord)
		authRequired.GET("/vehicles/:id/waybill", api.ExportVehicleWaybillPDF)
	}

	adminRequired := r.Group("/")
	adminRequired.Use(api.AuthRequired(), api.AdminRequired(), api.CSRFMiddleware())
	{
		adminRequired.GET("/users", api.UsersPage)
		adminRequired.GET("/users/new", api.AddUserPage)
		adminRequired.POST("/users/new", api.CreateUser)
		adminRequired.GET("/users/edit/:id", api.EditUserPage)
		adminRequired.POST("/users/edit/:id", api.UpdateUser)
		adminRequired.POST("/users/delete/:id", api.DeleteUser)
		adminRequired.GET("/settings", api.SettingsPage)
		adminRequired.GET("/cloud", api.CloudPage)
		adminRequired.GET("/cloud/connections", api.CloudConnectionsPage)
		adminRequired.GET("/cloud/devices", dav.Devices)
		adminRequired.POST("/cloud/devices", dav.CreateDevice)
		adminRequired.POST("/cloud/devices/:id/revoke", dav.RevokeDevice)
		adminRequired.GET("/cloud/items", api.CloudItems)
		adminRequired.POST("/cloud/action", api.MutateCloud)
		adminRequired.POST("/cloud/share/:id", api.SetCloudShare)
		adminRequired.POST("/cloud/upload", api.UploadCloudFile)
		adminRequired.GET("/cloud/file/:id", api.CloudFile)
		adminRequired.POST("/cloud/archive", api.CloudArchive)
		adminRequired.GET("/cloud/archive/:token", api.DownloadCloudArchive)
		adminRequired.POST("/settings/backup", api.CreateBackup)
		adminRequired.POST("/settings/telegram", api.SaveTelegramSettings)
		adminRequired.POST("/settings/telegram/sync", api.SyncTelegramContacts)
		adminRequired.POST("/settings/telegram/delete", api.DeleteTelegramContact)
	}

	galleryRequired := r.Group("/")
	galleryRequired.Use(api.AuthRequired(), api.AdminRequired(), api.CSRFMiddleware())
	{
		galleryRequired.GET("/gallery", api.GalleryPage)
		galleryRequired.GET("/gallery/image/:name", api.GalleryImage)
		galleryRequired.POST("/gallery/settings", api.SaveGallerySettings)
		galleryRequired.POST("/gallery/upload", api.UploadGalleryImages)
		galleryRequired.POST("/gallery/delete", api.DeleteGalleryImage)
		galleryRequired.POST("/gallery/edit", api.EditGalleryImage)
	}

	r.GET("/", func(c *gin.Context) {
		api.HomePage(c)
	})
}
