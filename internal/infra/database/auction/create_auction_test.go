package auction

import (
	"context"
	"fullcycle-auction_go/configuration/database/mongodb"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
)

// Teste de integração: roda apenas quando MONGODB_URL aponta para um MongoDB acessível
// (o serviço "test" do docker-compose já configura isso).
func TestCreateAuctionClosesAutomaticallyAfterInterval(t *testing.T) {
	if os.Getenv("MONGODB_URL") == "" {
		t.Skip("MONGODB_URL not set, skipping MongoDB integration test")
	}

	auctionInterval := 2 * time.Second
	t.Setenv("AUCTION_INTERVAL", auctionInterval.String())

	ctx := context.Background()
	database, err := mongodb.NewMongoDBConnection(ctx)
	if err != nil {
		t.Skipf("MongoDB not available: %v", err)
	}
	repository := NewAuctionRepository(database)

	auctionEntity, internalErr := auction_entity.CreateAuction(
		"Notebook", "Eletronicos", "Notebook usado em bom estado", auction_entity.Used)
	assert.Nil(t, internalErr)

	internalErr = repository.CreateAuction(ctx, auctionEntity)
	assert.Nil(t, internalErr)
	t.Cleanup(func() {
		repository.Collection.DeleteOne(ctx, bson.M{"_id": auctionEntity.Id})
	})

	auctionFound, internalErr := repository.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, internalErr)
	assert.Equal(t, auction_entity.Active, auctionFound.Status)

	time.Sleep(auctionInterval + time.Second)

	auctionFound, internalErr = repository.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, internalErr)
	assert.Equal(t, auction_entity.Completed, auctionFound.Status)
}
