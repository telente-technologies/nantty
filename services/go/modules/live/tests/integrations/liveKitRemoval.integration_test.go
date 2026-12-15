package integrations_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	"github.com/twitchtv/twirp"
	"nantty/modules/live/src/integrations"
)

type removalRoomService struct {
	livekit.RoomService
	request *livekit.RoomParticipantIdentity
	err     error
}

func (service *removalRoomService) RemoveParticipant(_ context.Context, request *livekit.RoomParticipantIdentity) (*livekit.RemoveParticipantResponse, error) {
	service.request = request
	return &livekit.RemoveParticipantResponse{}, service.err
}

func TestLiveKitRemovalSerializesRevocationCutoffAndErrors(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want twirp.ErrorCode
	}{
		{name: "removed"},
		{name: "already absent", err: twirp.NotFoundError("absent")},
		{name: "invalid cutoff", err: twirp.InvalidArgumentError("revoke_token_ts", "invalid"), want: twirp.InvalidArgument},
		{name: "server failure", err: twirp.InternalError("unavailable"), want: twirp.Internal},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := &removalRoomService{err: test.err}
			handler := livekit.NewRoomServiceServer(service, nil)
			var authorization string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				authorization = r.Header.Get("Authorization")
				handler.ServeHTTP(w, r)
			}))
			defer server.Close()
			controller := integrations.NewLiveKitRoomController(server.URL, "test-key", "test-secret")
			before := time.Now().Unix()
			err := controller.RemoveParticipant(context.Background(), "live-room", "guest-identity")
			after := time.Now().Unix()
			if test.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				var twirpErr twirp.Error
				if !errors.As(err, &twirpErr) || twirpErr.Code() != test.want {
					t.Fatalf("error = %v, want %s", err, test.want)
				}
			}
			request := service.request
			if request == nil || request.Room != "live-room" || request.Identity != "guest-identity" || request.RevokeTokenTs < before+1 || request.RevokeTokenTs > after+1 {
				t.Fatalf("unexpected serialized removal request: %+v (call seconds %d..%d)", request, before, after)
			}
			parsed, err := auth.ParseAPIToken(strings.TrimPrefix(authorization, "Bearer "))
			if err != nil {
				t.Fatalf("invalid authorization: %v", err)
			}
			_, claims, err := parsed.Verify("test-secret")
			if err != nil || claims.Video == nil || !claims.Video.RoomAdmin || claims.Video.Room != "live-room" {
				t.Fatalf("unexpected room authorization: %v", err)
			}
		})
	}
}

func TestLiveKitRemovalPropagatesTransportFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	controller := integrations.NewLiveKitRoomController(server.URL, "test-key", "test-secret")
	server.Close()
	if err := controller.RemoveParticipant(context.Background(), "live-room", "guest-identity"); err == nil {
		t.Fatal("expected transport error")
	}
}
