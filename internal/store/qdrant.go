package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pb "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type QdrantStore struct {
	conn           *grpc.ClientConn
	collectionsClient pb.CollectionsClient
	pointsClient   pb.PointsClient
	collectionName string
	vectorSize     uint64
}

type Point struct {
	Vector  []float32
	Payload map[string]interface{}
}

type SearchResult struct {
	Score   float32
	Payload map[string]interface{}
}

func NewQdrantStore(ctx context.Context, address, collectionName string) (*QdrantStore, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Qdrant: %w", err)
	}

	store := &QdrantStore{
		conn:           conn,
		collectionsClient: pb.NewCollectionsClient(conn),
		pointsClient:   pb.NewPointsClient(conn),
		collectionName: collectionName,
		vectorSize:     1024,
	}

	if err := store.ensureCollection(ctx); err != nil {
		conn.Close()
		return nil, err
	}

	return store, nil
}

func (s *QdrantStore) ensureCollection(ctx context.Context) error {
	_, err := s.collectionsClient.Get(ctx, &pb.GetCollectionInfoRequest{
		CollectionName: s.collectionName,
	})

	if err == nil {
		return nil
	}

	_, err = s.collectionsClient.Create(ctx, &pb.CreateCollection{
		CollectionName: s.collectionName,
		VectorsConfig: &pb.VectorsConfig{
			Config: &pb.VectorsConfig_Params{
				Params: &pb.VectorParams{
					Size:     s.vectorSize,
					Distance: pb.Distance_Cosine,
				},
			},
		},
	})

	if err != nil {
		return fmt.Errorf("failed to create collection: %w", err)
	}

	return nil
}

func (s *QdrantStore) Upsert(ctx context.Context, points []Point) error {
	pbPoints := make([]*pb.PointStruct, len(points))

	for i, p := range points {
		payload := make(map[string]*pb.Value)
		for k, v := range p.Payload {
			switch val := v.(type) {
			case string:
				payload[k] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: val}}
			case int:
				payload[k] = &pb.Value{Kind: &pb.Value_IntegerValue{IntegerValue: int64(val)}}
			case int64:
				payload[k] = &pb.Value{Kind: &pb.Value_IntegerValue{IntegerValue: val}}
			case float64:
				payload[k] = &pb.Value{Kind: &pb.Value_DoubleValue{DoubleValue: val}}
			case bool:
				payload[k] = &pb.Value{Kind: &pb.Value_BoolValue{BoolValue: val}}
			}
		}

		pbPoints[i] = &pb.PointStruct{
			Id: &pb.PointId{
				PointIdOptions: &pb.PointId_Uuid{Uuid: uuid.New().String()},
			},
			Vectors: &pb.Vectors{
				VectorsOptions: &pb.Vectors_Vector{
					Vector: &pb.Vector{Data: p.Vector},
				},
			},
			Payload: payload,
		}
	}

	waitUpsert := true
	_, err := s.pointsClient.Upsert(ctx, &pb.UpsertPoints{
		CollectionName: s.collectionName,
		Wait:           &waitUpsert,
		Points:         pbPoints,
	})

	if err != nil {
		return fmt.Errorf("failed to upsert points: %w", err)
	}

	return nil
}

func (s *QdrantStore) Search(ctx context.Context, vector []float32, limit int) ([]SearchResult, error) {
	resp, err := s.pointsClient.Search(ctx, &pb.SearchPoints{
		CollectionName: s.collectionName,
		Vector:         vector,
		Limit:          uint64(limit),
		WithPayload:    &pb.WithPayloadSelector{SelectorOptions: &pb.WithPayloadSelector_Enable{Enable: true}},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}

	results := make([]SearchResult, len(resp.Result))
	for i, hit := range resp.Result {
		payload := make(map[string]interface{})
		for k, v := range hit.Payload {
			switch val := v.Kind.(type) {
			case *pb.Value_StringValue:
				payload[k] = val.StringValue
			case *pb.Value_IntegerValue:
				payload[k] = float64(val.IntegerValue)
			case *pb.Value_DoubleValue:
				payload[k] = val.DoubleValue
			case *pb.Value_BoolValue:
				payload[k] = val.BoolValue
			}
		}

		results[i] = SearchResult{
			Score:   hit.Score,
			Payload: payload,
		}
	}

	return results, nil
}

func (s *QdrantStore) Close() error {
	return s.conn.Close()
}

func (s *QdrantStore) DeleteCollection(ctx context.Context) error {
	_, err := s.collectionsClient.Delete(ctx, &pb.DeleteCollection{
		CollectionName: s.collectionName,
	})
	return err
}
