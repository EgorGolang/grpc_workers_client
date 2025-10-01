package main

import (
	"context"
	"google.golang.org/grpc"
	pb "grpc_workers_client/workers/proto"
	"log"
	"time"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatal("did not connect", err)
	}
	defer conn.Close()
	client := pb.NewEmployeeServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	employee, err := client.CreateEmployee(ctx, &pb.CreateEmployeeRequest{
		Name:     "Ivan",
		Position: "Junior",
		Salary:   1000,
	})
	if err != nil {
		log.Fatalf("CreateEmployee err: %v", err)
	} else {
		log.Printf("CreateEmployee success: %v", employee)
	}

	getResp, err := client.GetEmployee(ctx, &pb.GetEmployeeRequest{Id: 1})
	if err != nil {
		log.Fatalf("GetEmployee err: %v", err)
	}
	log.Printf("GetEmployee success: %v", getResp)

	updateResp, err := client.UpdateEmployee(ctx, &pb.UpdateEmployeeRequest{
		Id:       1,
		Name:     "Ivan2",
		Position: "Middle",
		Salary:   1100,
	})
	if err != nil {
		log.Fatalf("UpdateEmployee err: %v", err)
	}
	log.Printf("UpdateEmployee success: %v", updateResp)

	deleteResp, err := client.DeleteEmployee(ctx, &pb.DeleteEmployeeRequest{Id: 2})
	if err != nil {
		log.Fatalf("DeleteEmployee err: %v", err)
	}
	log.Printf("DeleteEmployee success: %v", deleteResp)
}
