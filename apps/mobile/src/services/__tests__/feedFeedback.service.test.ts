import { QueryClient } from "@tanstack/react-query";

import { api } from "../core/apiClient.service";
import { sendFeedFeedbackAndHidePost } from "../feed/feedFeedback.service";

jest.mock("../core/apiClient.service", () => ({ api: { post: jest.fn() } }));

const post = api.post as jest.Mock;

describe("feed feedback", () => {
  beforeEach(() => post.mockReset());

  it("hides confirmed feedback from feed and clips without changing creator suggestions", async () => {
    post.mockResolvedValue(undefined);
    const client = new QueryClient();
    const page = { data: [{ id: "post-1" }, { id: "post-2" }], nextCursor: null };
    const suggestions = { data: [{ id: "post-1", user: { id: "user-1" } }] };
    client.setQueryData(["feed", "forYou"], { pages: [page], pageParams: [undefined] });
    client.setQueryData(["clips", "forYou"], { pages: [page], pageParams: [undefined] });
    client.setQueryData(["clips", "followingEmpty", "creators"], suggestions);

    await sendFeedFeedbackAndHidePost(client, "post-1", "not_interested");

    expect(post).toHaveBeenCalledWith("/api/v1/feeds/feedback", { postId: "post-1", kind: "notInterested" });
    for (const key of [["feed", "forYou"], ["clips", "forYou"]]) {
      expect(client.getQueryData(key)).toEqual({ pages: [{ ...page, data: [{ id: "post-2" }] }], pageParams: [undefined] });
    }
    expect(client.getQueryData(["clips", "followingEmpty", "creators"])).toBe(suggestions);
  });

  it("does not undo a successful concurrent hide when another request fails", async () => {
    let rejectFirst: (error: Error) => void = () => { throw new Error("Request not started"); };
    post.mockImplementationOnce(() => new Promise((_, reject) => { rejectFirst = reject; }));
    post.mockResolvedValueOnce(undefined);
    const client = new QueryClient();
    client.setQueryData(["feed", "forYou"], { pages: [{ data: [{ id: "post-1" }, { id: "post-2" }] }], pageParams: [undefined] });

    const first = sendFeedFeedbackAndHidePost(client, "post-1", "hide");
    const firstFailure = expect(first).rejects.toThrow("offline");
    await sendFeedFeedbackAndHidePost(client, "post-2", "hide");
    rejectFirst(new Error("offline"));
    await firstFailure;

    expect(client.getQueryData(["feed", "forYou"])).toEqual({ pages: [{ data: [{ id: "post-1" }] }], pageParams: [undefined] });
  });
});
