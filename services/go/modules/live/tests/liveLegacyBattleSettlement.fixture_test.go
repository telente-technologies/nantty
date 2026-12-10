package live_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/live/src/middlewares"
	"nantty/modules/live/src/modules/battles"
	giftcontrollers "nantty/modules/live/src/modules/gifts/controllers"
)

type battleScene struct {
	harness *liveHarness
	liveId  string
	host    liveUser
	first   liveUser
	second  liveUser
	fan     liveUser
}

func newBattleScene(t *testing.T) battleScene {
	harness := startLiveModuleAgainstFreshSchema(t)
	scene := battleScene{harness: harness, host: harness.newUser("host", "creator"), first: harness.newUser("first", "creator"), second: harness.newUser("second", "buyer"), fan: harness.newUser("fan", "buyer")}
	scene.liveId = harness.goLive(scene.host, nil)
	harness.putOnStage(scene.liveId, scene.host, scene.first)
	harness.putOnStage(scene.liveId, scene.host, scene.second)

	productionServer := harness.server
	mux := http.NewServeMux()
	mux.Handle("/", productionServer.Config.Handler)
	battles.Mount(mux, harness.module.Container)
	controller := giftcontrollers.GiftsController{Container: harness.module.Container}
	idempotent := middlewares.Idempotent(harness.module.Container)
	mux.Handle("POST /api/v1/live/gifts", idempotent(controller.SendGift))
	mux.Handle("POST /api/v1/lives/{liveId}/gifts", idempotent(controller.SendGiftToPathLive))
	testOnlyServer := httptest.NewServer(mux)
	harness.server = testOnlyServer
	t.Cleanup(func() {
		testOnlyServer.Close()
		harness.server = productionServer
	})
	return scene
}

func (scene battleScene) createBattle(winnerTakesAll bool, participants ...liveUser) map[string]any {
	ids := make([]string, 0, len(participants))
	for _, participant := range participants {
		ids = append(ids, participant.id.String())
	}
	return scene.harness.expect("POST", "/api/v1/lives/"+scene.liveId+"/battles", &scene.host, uuid.NewString(), map[string]any{
		"participantUserIds": ids, "durationSeconds": 60, "winnerTakesAll": winnerTakesAll,
	}, http.StatusOK)
}

func (scene battleScene) respond(user liveUser, battleId, action string) map[string]any {
	return scene.harness.expect("POST", "/api/v1/battles/"+battleId+"/"+action, &user, "", nil, http.StatusOK)
}

func (scene battleScene) gift(receiver liveUser, giftId string, quantity int) map[string]any {
	return scene.harness.expect("POST", "/api/v1/live/gifts", &scene.fan, uuid.NewString(), map[string]any{
		"liveId": scene.liveId, "giftId": giftId, "quantity": quantity, "receiverUserId": receiver.id.String(),
	}, http.StatusCreated)
}

func (scene battleScene) stage() map[string]any { return scene.harness.stage(scene.liveId, scene.host) }

func (scene battleScene) waitForBattleState(state string) map[string]any {
	scene.harness.t.Helper()
	var battle map[string]any
	waitUntil(scene.harness.t, func() bool {
		active, _ := scene.stage()["activeBattle"].(map[string]any)
		battle = active
		return active != nil && active["state"] == state
	})
	return battle
}

func (scene battleScene) startRunningBattle(winnerTakesAll bool, participants ...liveUser) string {
	proposal := scene.createBattle(winnerTakesAll, participants...)
	if winnerTakesAll {
		battleId := proposal["battleProposal"].(map[string]any)["id"].(string)
		for _, participant := range participants[1:] {
			scene.respond(participant, battleId, "accept")
		}
	}
	battle := scene.waitForBattleState("countdown")
	scene.harness.clock.Advance(4 * time.Second)
	scene.waitForBattleState("active")
	return battle["id"].(string)
}
