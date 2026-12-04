package classroom

import "github.com/gorilla/mux"

func RegisterRoutes(router *mux.Router, service Service) {
	handler := NewHandler(service)
	router.HandleFunc("/classrooms", handler.CreateClassroom).Methods("POST")
	router.HandleFunc("/classrooms", handler.ListClassrooms).Methods("GET")
	router.HandleFunc("/classrooms/{id}/status", handler.UpdateClassroomStatus).Methods("PUT")
	router.HandleFunc("/classrooms/{id}/participants", handler.AddParticipant).Methods("POST")
	router.HandleFunc("/classrooms/{id}/participants", handler.ListParticipants).Methods("GET")
	router.HandleFunc("/classrooms/{id}/participants/{userID}", handler.RemoveParticipant).Methods("DELETE")
	router.HandleFunc("/classrooms/{id}/invitations", handler.CreateInvitation).Methods("POST")
	router.HandleFunc("/classrooms/{id}/invitations", handler.ListInvitations).Methods("GET")
	router.HandleFunc("/classrooms/{id}/invitations/{invitationID}", handler.RevokeInvitation).Methods("DELETE")
	router.HandleFunc("/classroom-invitations/{token}/accept", handler.AcceptInvitation).Methods("POST")
	router.HandleFunc("/classrooms/{id}/collaborators", handler.AddCollaborator).Methods("POST")
	router.HandleFunc("/classrooms/{id}/collaborators", handler.ListCollaborators).Methods("GET")
	router.HandleFunc("/classrooms/{id}/collaborators/{userID}", handler.RemoveCollaborator).Methods("DELETE")
	router.HandleFunc("/classrooms/{id}/activities", handler.CreateActivity).Methods("POST")
	router.HandleFunc("/classrooms/{id}/activities", handler.ListActivities).Methods("GET")
	router.HandleFunc("/classrooms/{id}/activities/{activityID}/status", handler.UpdateActivityStatus).Methods("PUT")
}

func RegisterPublicRoutes(router *mux.Router, service Service) {
	handler := NewHandler(service)
	router.HandleFunc("/classroom-invitations/{token}", handler.GetInvitationPreview).Methods("GET")
}
