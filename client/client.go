package main

import (
	"context"
	"log"
	"time"

	pb "grpc-student/studentpb"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewStudentServiceClient(conn)

	// --- GetStudent ---
	ctx1, cancel1 := context.WithTimeout(context.Background(), time.Second)
	defer cancel1()

	res, err := client.GetStudent(ctx1, &pb.StudentRequest{Id: 101})
	if err != nil {
		log.Fatalf("Error calling GetStudent: %v", err)
	}

	log.Printf("Student Info:")
	log.Printf("ID: %d", res.Id)
	log.Printf("Name: %s", res.Name)
	log.Printf("Major: %s", res.Major)
	log.Printf("Email: %s", res.Email)
	log.Printf("Phone: %s", res.Phone)

	// --- ListStudents ---
	log.Println("---")
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second)
	defer cancel2()

	listRes, err := client.ListStudents(ctx2, &pb.Empty{})
	if err != nil {
		log.Fatalf("Error calling ListStudents: %v", err)
	}

	log.Printf("All Students:")
	for _, s := range listRes.Student {
		log.Printf("ID: %d | Name: %s | Major: %s | Email: %s | Phone: %s", s.Id, s.Name, s.Major, s.Email, s.Phone)
	}
}
