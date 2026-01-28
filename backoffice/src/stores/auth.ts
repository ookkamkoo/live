import { defineStore } from "pinia";

export const useAuthStore = defineStore("auth", {
  state: () => ({
    accessToken: localStorage.getItem("accessToken") || "",
    user: null as null | { id: string; name: string; role?: string },
  }),
  getters: {
    isAuthed: (s) => !!s.accessToken,
  },
  actions: {
    setSession(payload: { token: string; user: any }) {
      this.accessToken = payload.token;
      this.user = payload.user;
      localStorage.setItem("accessToken", payload.token);
    },
    logout() {
      this.accessToken = "";
      this.user = null;
      localStorage.removeItem("accessToken");
    },
  },
});
