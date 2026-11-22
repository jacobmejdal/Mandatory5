package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	pb "github.com/jacobmejdal/Mandatory5/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {

	if len(os.Args) < 3 {
		log.Fatal("usage: go run client.go <bidder> <amount>")
	}

	bidder, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	amount, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(
		"Submitting bid: bidder=%d amount=%d\n",
		bidder,
		amount,
	)

	// Begge servere. Primary først.
	addrs := []string{"localhost:50051", "localhost:50052"}

	// Id'et laves én gang, så et gentaget bud har samme id.
	req := &pb.BidRequest{
		Bidder: int32(bidder),
		Amount: int32(amount),
		Id:     time.Now().UnixNano(),
	}

	for _, addr := range addrs {
		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("could not connect to %s: %v", addr, err)
			continue
		}
		client := pb.NewAuctionClient(conn)

		// Place bid
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		bidReply, err := client.Bid(ctx, req)
		cancel()
		if err != nil {
			log.Printf("server %s did not respond, trying next: %v", addr, err)
			conn.Close()
			continue
		}

		fmt.Println("Bid outcome:", bidReply.Outcome)

		// Query auction status
		result, err := client.Result(
			context.Background(),
			&pb.ResultRequest{},
		)

		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf(
			"Highest bidder: %d\nHighest bid: %d\nAuction over: %t\n",
			result.HighestBidder,
			result.Amount,
			result.AuctionOver)

		return
	}
	log.Fatal("no server responded")
}
