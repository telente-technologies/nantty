import { api } from "../core/apiClient.service";

export interface PersonalAccountList {
  readonly id: string;
  readonly name: string;
  readonly containsTarget: boolean;
}

export const accountControlsService = {
  fetchMuteStatus: (userId: string) => api.get<{ readonly muted: boolean }>(`/api/v1/users/${encodeURIComponent(userId)}/mute`),
  muteUser: (userId: string) => api.put<void>(`/api/v1/users/${encodeURIComponent(userId)}/mute`),
  unmuteUser: (userId: string) => api.delete<void>(`/api/v1/users/${encodeURIComponent(userId)}/mute`),
  fetchLists: (targetUserId: string) => api.getList<PersonalAccountList>("/api/v1/users/me/lists", { targetUserId }),
  createList: (name: string) => api.post<PersonalAccountList>("/api/v1/users/me/lists", { name }),
  addToList: (listId: string, accountId: string) => api.put<void>(`/api/v1/users/me/lists/${encodeURIComponent(listId)}/members/${encodeURIComponent(accountId)}`),
  removeFromList: (listId: string, accountId: string) => api.delete<void>(`/api/v1/users/me/lists/${encodeURIComponent(listId)}/members/${encodeURIComponent(accountId)}`),
};
