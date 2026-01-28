import { createRouter, createWebHistory } from "vue-router";
import { useAuthStore } from "@/stores/auth";

// pages
import Login from "@/pages/Login.vue";
import Dashboard from "@/pages/DashboardPage.vue";
import RoomsPage from "@/pages/RoomsPage.vue";
import DealerPage from "@/pages/DealerPage.vue";
import GamesTablesPage from "@/pages/GamesTablesPage.vue";
import RoundsResultsPage from "@/pages/RoundsResultsPage.vue";
import BetsPage from "@/pages/BetsPage.vue";
import HistoryPage from "@/pages/HistoryPage.vue";
import PlayersPage from "@/pages/PlayersPage.vue";
import SettingSystemPage from "@/pages/SettingSystemPage.vue";
import AdminUsers from "@/pages/AdminUsers.vue";

// layout
import MainLayout from "../layouts/MainLayout.vue";

// 👉 layout ว่าง สำหรับ nested route
// const EmptyLayout = { template: "<router-view />" };

const router = createRouter({
  history: createWebHistory(),
  routes: [
    // ---------- Public ----------
    { path: "/login", component: Login, meta: { public: true } },

    // ---------- Protected ----------
    {
      path: "/",
      component: MainLayout,
      redirect: "/dashboard",
      children: [
        { path: "dashboard", component: Dashboard },

        // ===== Live =====
        {
          path: "live",
          redirect: "/live/rooms",
          children: [
            { path: "rooms", component: RoomsPage },
            { path: "dealers", component: DealerPage },
          ],
        },

        // ===== Game =====
        {
          path: "game",
          redirect: "/game/games",
          children: [
            { path: "games", component: GamesTablesPage },
            { path: "rounds", component: RoundsResultsPage },
            { path: "bets", component: BetsPage },
          ],
        },

        // ===== Player =====
        {
          path: "player",
          redirect: "/player/players",
          children: [
            { path: "players", component: PlayersPage },
          ],
        },

        // ===== History =====
        { path: "history", component: HistoryPage },
        { path: "users", component: AdminUsers },
        { path: "settings", component: SettingSystemPage },
      ],
    },
  ],
});

/**
 * Auth Guard
 */
router.beforeEach((to) => {
  const auth = useAuthStore();

  if (to.meta.public) return true;
  if (!auth.isAuthed) return "/login";

  return true;
});

export default router;
