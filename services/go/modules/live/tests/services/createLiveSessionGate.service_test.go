package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"nantty/modules/live/src/container"
	liveerrors "nantty/modules/live/src/errors"
	"nantty/modules/live/src/interfaces"
	"nantty/modules/live/src/services"
	"nantty/modules/live/src/types"
)

func TestOnlyCreatorProgramMembersCanGoLive(t *testing.T) {
	creator := uuid.New()
	service := services.NewLiveService(&container.Container{Directory: creatorDirectory{participants: map[uuid.UUID]interfaces.Participant{
		creator: {Id: creator, IsCreatorProgramMember: true},
	}}})
	for _, roles := range [][]string{nil, {"buyer"}, {"seller"}, {"buyer", "seller"}, {"admin"}, {"creator"}} {
		userId := uuid.New()
		err := service.EnsureCreatorProgramMember(context.Background(), userId)
		if !errors.Is(err, liveerrors.CreatorProgramNeeded) {
			t.Errorf("roles %v: expected CreatorProgramNeeded, got %v", roles, err)
		}
		_, err = service.CreateLiveSession(context.Background(), types.Actor{UserId: userId, Roles: roles}, types.CreateLiveSessionInput{Title: "hi", Category: "justChatting", Visibility: "public"})
		if !errors.Is(err, liveerrors.CreatorProgramNeeded) {
			t.Errorf("roles %v must not bypass the creator directory check, got %v", roles, err)
		}
	}
	if err := service.EnsureCreatorProgramMember(context.Background(), creator); err != nil {
		t.Fatalf("approved creator who is also a seller should pass creator gate, got %v", err)
	}
}

func TestCreatorEligibilityFailsClosedWhenDirectoryIsUnavailable(t *testing.T) {
	service := services.NewLiveService(&container.Container{})
	if err := service.EnsureCreatorProgramMember(context.Background(), uuid.New()); !errors.Is(err, liveerrors.CreatorEligibilityUnavailable) {
		t.Fatalf("missing eligibility directory should fail closed as unavailable, got %v", err)
	}
}

type creatorDirectory struct {
	participants map[uuid.UUID]interfaces.Participant
}

func (directory creatorDirectory) LookupParticipants(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]interfaces.Participant, error) {
	result := make(map[uuid.UUID]interfaces.Participant)
	for _, id := range ids {
		if participant, ok := directory.participants[id]; ok {
			result[id] = participant
		}
	}
	return result, nil
}
