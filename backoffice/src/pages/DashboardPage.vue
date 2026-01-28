<template>
  <div>
    <a-page-header title="แดชบอร์ด" sub-title="ภาพรวมระบบ Live Casino" />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="ผู้เล่นออนไลน์" :value="stats.onlinePlayers" />
          <div class="sub">วันนี้ +{{ stats.newPlayersToday }} ผู้เล่นใหม่</div>
        </a-card>
      </a-col>

      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="โต๊ะที่กำลังถ่ายทอดสด" :value="stats.liveTables" />
          <div class="sub">รวมทั้งหมด {{ stats.totalTables }} โต๊ะ</div>
        </a-card>
      </a-col>

      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic
            title="ยอดเดิมพันวันนี้"
            :value="stats.todayBetAmount"
            :precision="0"
            suffix="฿"
          />
          <div class="sub">Net P/L: {{ stats.todayNetPL }}฿</div>
        </a-card>
      </a-col>

      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="ถอนเงินรออนุมัติ" :value="stats.pendingWithdraw" />
          <div class="sub">ยอดรวม {{ stats.pendingWithdrawAmount }}฿</div>
        </a-card>
      </a-col>
    </a-row>

    <!-- Middle: Live Tables + System -->
    <a-row :gutter="[16, 16]" style="margin-top: 16px">
      <!-- Live Tables -->
      <a-col :xs="24" :md="14">
        <a-card title="โต๊ะที่กำลัง Live" :loading="loading">
          <a-table
            :columns="tableColumns"
            :data-source="liveTables"
            row-key="id"
            size="middle"
            :pagination="{ pageSize: 5 }"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'status'">
                <a-tag v-if="record.status === 'LIVE'" color="green">LIVE</a-tag>
                <a-tag v-else color="default">OFFLINE</a-tag>
              </template>

              <template v-else-if="column.key === 'action'">
                <a-space>
                  <a-button size="small" type="link">ดู</a-button>
                  <a-button size="small" type="link">ควบคุม</a-button>
                </a-space>
              </template>
            </template>
          </a-table>
        </a-card>
      </a-col>

      <!-- System Status -->
      <a-col :xs="24" :md="10">
        <a-card title="สถานะระบบ" :loading="loading">
          <div class="status-item">
            <div class="status-label">API</div>
            <a-tag :color="health.api ? 'green' : 'red'">
              {{ health.api ? "OK" : "DOWN" }}
            </a-tag>
          </div>

          <div class="status-item">
            <div class="status-label">Database</div>
            <a-tag :color="health.db ? 'green' : 'red'">
              {{ health.db ? "OK" : "DOWN" }}
            </a-tag>
          </div>

          <div class="status-item">
            <div class="status-label">Stream Server</div>
            <a-tag :color="health.stream ? 'green' : 'red'">
              {{ health.stream ? "OK" : "DOWN" }}
            </a-tag>
          </div>

          <a-divider />

          <div class="status-item">
            <div class="status-label">CPU</div>
            <a-progress :percent="stats.cpu" />
          </div>

          <div class="status-item">
            <div class="status-label">Memory</div>
            <a-progress :percent="stats.memory" />
          </div>

          <div class="status-item">
            <div class="status-label">Storage</div>
            <a-progress :percent="stats.storage" />
          </div>
        </a-card>
      </a-col>
    </a-row>

    <!-- Bottom: Activity -->
    <a-row :gutter="[16, 16]" style="margin-top: 16px">
      <a-col :xs="24">
        <a-card title="กิจกรรมล่าสุด" :loading="loading">
          <a-table
            :columns="activityColumns"
            :data-source="activities"
            row-key="id"
            size="middle"
            :pagination="{ pageSize: 6 }"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'type'">
                <a-tag v-if="record.type === 'login'" color="green">LOGIN</a-tag>
                <a-tag v-else-if="record.type === 'finance'" color="gold">FINANCE</a-tag>
                <a-tag v-else-if="record.type === 'stream'" color="blue">STREAM</a-tag>
                <a-tag v-else color="default">SYSTEM</a-tag>
              </template>
            </template>
          </a-table>
        </a-card>
      </a-col>
    </a-row>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";

const loading = ref(false);

type Stats = {
  onlinePlayers: number;
  newPlayersToday: number;
  liveTables: number;
  totalTables: number;
  todayBetAmount: number;
  todayNetPL: number;
  pendingWithdraw: number;
  pendingWithdrawAmount: number;
  cpu: number;
  memory: number;
  storage: number;
};

const stats = ref<Stats>({
  onlinePlayers: 0,
  newPlayersToday: 0,
  liveTables: 0,
  totalTables: 0,
  todayBetAmount: 0,
  todayNetPL: 0,
  pendingWithdraw: 0,
  pendingWithdrawAmount: 0,
  cpu: 35,
  memory: 58,
  storage: 42,
});

const health = ref({
  api: true,
  db: true,
  stream: true,
});

type LiveTable = {
  id: number;
  name: string;
  game: string;
  dealer: string;
  viewers: number;
  status: "LIVE" | "OFFLINE";
};

const liveTables = ref<LiveTable[]>([
  { id: 1, name: "Baccarat A", game: "Baccarat", dealer: "Dealer 01", viewers: 128, status: "LIVE" },
  { id: 2, name: "Roulette 1", game: "Roulette", dealer: "Dealer 07", viewers: 64, status: "LIVE" },
  { id: 3, name: "Dragon Tiger", game: "Dragon Tiger", dealer: "Dealer 03", viewers: 39, status: "LIVE" },
]);

const tableColumns = [
  { title: "โต๊ะ", dataIndex: "name", key: "name" },
  { title: "เกม", dataIndex: "game", key: "game", width: 140 },
  { title: "ดีลเลอร์", dataIndex: "dealer", key: "dealer", width: 140 },
  { title: "ผู้ชม", dataIndex: "viewers", key: "viewers", width: 90 },
  { title: "สถานะ", key: "status", width: 100 },
  { title: "จัดการ", key: "action", width: 130 },
];

type Activity = {
  id: number;
  time: string;
  type: "login" | "finance" | "stream" | "system";
  action: string;
  by: string;
};

const activities = ref<Activity[]>([
  { id: 1, time: "2026-01-26 10:12", type: "login", action: "Admin login", by: "admin" },
  { id: 2, time: "2026-01-26 10:20", type: "stream", action: "Restart stream: Baccarat A", by: "moderator" },
  { id: 3, time: "2026-01-26 10:28", type: "finance", action: "Approve withdraw #10231", by: "finance01" },
  { id: 4, time: "2026-01-26 10:35", type: "system", action: "Update system settings", by: "admin" },
]);

const activityColumns = [
  { title: "เวลา", dataIndex: "time", key: "time", width: 170 },
  { title: "ประเภท", key: "type", width: 120 },
  { title: "เหตุการณ์", dataIndex: "action", key: "action" },
  { title: "โดย", dataIndex: "by", key: "by", width: 140 },
];

onMounted(async () => {
  loading.value = true;
  try {
    // TODO: เรียก API dashboard เช่น:
    // const { data } = await http.get("/api/v1/dashboard");
    // stats.value = data.data.stats
    // liveTables.value = data.data.liveTables
    // activities.value = data.data.activities
    // health.value = data.data.health

    // demo mock
    stats.value.onlinePlayers = 412;
    stats.value.newPlayersToday = 27;
    stats.value.liveTables = 3;
    stats.value.totalTables = 12;
    stats.value.todayBetAmount = 1523400;
    stats.value.todayNetPL = 48210;
    stats.value.pendingWithdraw = 6;
    stats.value.pendingWithdrawAmount = 98000;
  } finally {
    loading.value = false;
  }
});
</script>

<style scoped>
.sub {
  margin-top: 6px;
  opacity: 0.7;
  font-size: 12px;
}

.status-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.status-label {
  font-weight: 600;
}
</style>
