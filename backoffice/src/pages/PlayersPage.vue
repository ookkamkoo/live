<template>
  <div>
    <a-page-header
      title="ผู้เล่น"
      sub-title="จัดการและตรวจสอบข้อมูลผู้เล่นในระบบ"
    />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="ผู้เล่นทั้งหมด" :value="summary.total" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="ออนไลน์" :value="summary.online" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="ถูกระงับ" :value="summary.banned" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="สมัครวันนี้" :value="summary.today" />
        </a-card>
      </a-col>
    </a-row>

    <a-card style="margin-top:16px" title="รายชื่อผู้เล่น" :loading="loading">
      <!-- Filters -->
      <a-space wrap style="margin-bottom:12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหา username / id"
          style="width:260px"
          allow-clear
        />

        <a-select v-model:value="statusFilter" style="width:180px">
          <a-select-option value="all">ทุกสถานะ</a-select-option>
          <a-select-option value="active">Active</a-select-option>
          <a-select-option value="banned">Banned</a-select-option>
        </a-select>

        <a-button @click="reload" :loading="loading">รีเฟรช</a-button>
      </a-space>

      <!-- Table -->
      <a-table
        :columns="columns"
        :data-source="filteredPlayers"
        row-key="id"
        size="middle"
        :pagination="{ pageSize: 10 }"
      >
        <template #bodyCell="{ column, record }">
          <!-- Status -->
          <template v-if="column.key === 'status'">
            <a-tag v-if="record.status === 'active'" color="green">ACTIVE</a-tag>
            <a-tag v-else color="red">BANNED</a-tag>
          </template>

          <!-- Balance -->
          <template v-else-if="column.key === 'balance'">
            <b>{{ record.balance.toLocaleString() }}</b> ฿
          </template>

          <!-- Action -->
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link" @click="viewPlayer(record)">
                ดู
              </a-button>
              <a-button
                v-if="record.status === 'active'"
                size="small"
                type="link"
                danger
                @click="banPlayer(record)"
              >
                แบน
              </a-button>
              <a-button
                v-else
                size="small"
                type="link"
                @click="unbanPlayer(record)"
              >
                ปลดแบน
              </a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- Detail Modal -->
    <a-modal
      v-model:open="detailOpen"
      title="ข้อมูลผู้เล่น"
      ok-text="ปิด"
      cancel-button-props="{ style: { display: 'none' } }"
      @ok="detailOpen = false"
    >
      <template v-if="selected">
        <a-descriptions bordered size="small" :column="1">
          <a-descriptions-item label="ID">{{ selected.id }}</a-descriptions-item>
          <a-descriptions-item label="Username">{{ selected.username }}</a-descriptions-item>
          <a-descriptions-item label="ยอดเงิน">{{ selected.balance }} ฿</a-descriptions-item>
          <a-descriptions-item label="สถานะ">{{ selected.status }}</a-descriptions-item>
          <a-descriptions-item label="สมัครเมื่อ">{{ selected.createdAt }}</a-descriptions-item>
          <a-descriptions-item label="IP ล่าสุด">{{ selected.lastIp }}</a-descriptions-item>
        </a-descriptions>
      </template>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { message } from "ant-design-vue";

type PlayerStatus = "active" | "banned";

type Player = {
  id: number;
  username: string;
  balance: number;
  status: PlayerStatus;
  createdAt: string;
  lastIp: string;
};

const loading = ref(false);
const keyword = ref("");
const statusFilter = ref<"all" | PlayerStatus>("all");

const players = ref<Player[]>([
  {
    id: 1001,
    username: "player01",
    balance: 15200,
    status: "active",
    createdAt: "2026-01-20 12:30",
    lastIp: "203.0.113.12",
  },
  {
    id: 1002,
    username: "player02",
    balance: 0,
    status: "banned",
    createdAt: "2026-01-22 09:10",
    lastIp: "203.0.113.25",
  },
  {
    id: 1003,
    username: "player03",
    balance: 8900,
    status: "active",
    createdAt: "2026-01-26 08:45",
    lastIp: "203.0.113.77",
  },
]);

const columns = [
  { title: "ID", dataIndex: "id", key: "id", width: 90 },
  { title: "Username", dataIndex: "username", key: "username", width: 160 },
  { title: "ยอดเงิน", key: "balance", width: 140 },
  { title: "สถานะ", key: "status", width: 120 },
  { title: "สมัครเมื่อ", dataIndex: "createdAt", key: "createdAt", width: 170 },
  { title: "จัดการ", key: "action", width: 180 },
];

const filteredPlayers = computed(() => {
  const kw = keyword.value.toLowerCase();

  return players.value.filter((p) => {
    const kwOk =
      kw === "" ||
      p.username.toLowerCase().includes(kw) ||
      p.id.toString().includes(kw);

    const statusOk =
      statusFilter.value === "all" ? true : p.status === statusFilter.value;

    return kwOk && statusOk;
  });
});

const summary = computed(() => {
  const total = players.value.length;
  const online = players.value.filter((p) => p.status === "active").length;
  const banned = players.value.filter((p) => p.status === "banned").length;
  const today = players.value.filter((p) =>
    p.createdAt.startsWith("2026-01-26")
  ).length;

  return { total, online, banned, today };
});

/* actions */
const detailOpen = ref(false);
const selected = ref<Player | null>(null);

function viewPlayer(p: Player) {
  selected.value = p;
  detailOpen.value = true;
}

function banPlayer(p: Player) {
  players.value = players.value.map((x) =>
    x.id === p.id ? { ...x, status: "banned" } : x
  );
  message.warning(`แบนผู้เล่น ${p.username}`);
}

function unbanPlayer(p: Player) {
  players.value = players.value.map((x) =>
    x.id === p.id ? { ...x, status: "active" } : x
  );
  message.success(`ปลดแบนผู้เล่น ${p.username}`);
}

function reload() {
  loading.value = true;
  try {
    message.success("รีเฟรชข้อมูลเรียบร้อย");
    // TODO: call API /api/v1/players
  } finally {
    loading.value = false;
  }
}
</script>
