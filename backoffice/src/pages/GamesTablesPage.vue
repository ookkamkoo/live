<template>
  <div>
    <a-page-header
      title="เกม & โต๊ะ"
      sub-title="จัดการเกม โต๊ะถ่ายทอดสด และการตั้งค่าโต๊ะ"
    />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="เกมทั้งหมด" :value="summary.games" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="โต๊ะทั้งหมด" :value="summary.tables" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="โต๊ะ LIVE" :value="summary.live" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="MAINTENANCE" :value="summary.maintenance" />
        </a-card>
      </a-col>
    </a-row>

    <!-- Games -->
    <a-card title="รายการเกม" style="margin-top:16px">
      <a-table
        :columns="gameColumns"
        :data-source="games"
        row-key="id"
        size="middle"
        :pagination="false"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag :color="record.status === 'ACTIVE' ? 'green' : 'red'">
              {{ record.status }}
            </a-tag>
          </template>

          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link">แก้ไข</a-button>
              <a-button size="small" type="link" danger>ปิดเกม</a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- Tables -->
    <a-card title="รายการโต๊ะ" style="margin-top:16px" :loading="loading">
      <a-space wrap style="margin-bottom: 12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหาโต๊ะ / เกม"
          style="width: 240px"
          allow-clear
        />

        <a-select v-model:value="statusFilter" style="width: 180px">
          <a-select-option value="all">ทุกสถานะ</a-select-option>
          <a-select-option value="LIVE">LIVE</a-select-option>
          <a-select-option value="OFFLINE">OFFLINE</a-select-option>
          <a-select-option value="MAINTENANCE">MAINTENANCE</a-select-option>
        </a-select>

        <a-button type="primary">เพิ่มโต๊ะ</a-button>
      </a-space>

      <a-table
        :columns="tableColumns"
        :data-source="filteredTables"
        row-key="id"
        size="middle"
        :pagination="{ pageSize: 8 }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag
              v-if="record.status === 'LIVE'"
              color="green"
            >LIVE</a-tag>

            <a-tag
              v-else-if="record.status === 'OFFLINE'"
              color="default"
            >OFFLINE</a-tag>

            <a-tag
              v-else
              color="orange"
            >MAINTENANCE</a-tag>
          </template>

          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link">ดู</a-button>
              <a-button size="small" type="link">แก้ไข</a-button>
              <a-button size="small" type="link" danger>ปิดโต๊ะ</a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

type GameStatus = "ACTIVE" | "INACTIVE";
type TableStatus = "LIVE" | "OFFLINE" | "MAINTENANCE";

type Game = {
  id: number;
  name: string;
  code: string;
  status: GameStatus;
};

type Table = {
  id: number;
  name: string;
  game: string;
  dealer?: string;
  status: TableStatus;
  minBet: number;
  maxBet: number;
};

const loading = ref(false);
const keyword = ref("");
const statusFilter = ref<"all" | TableStatus>("all");

const games = ref<Game[]>([
  { id: 1, name: "Baccarat", code: "BAC", status: "ACTIVE" },
  { id: 2, name: "Roulette", code: "ROL", status: "ACTIVE" },
  { id: 3, name: "Dragon Tiger", code: "DT", status: "ACTIVE" },
]);

const tables = ref<Table[]>([
  {
    id: 1,
    name: "Baccarat A",
    game: "Baccarat",
    dealer: "Dealer 01",
    status: "LIVE",
    minBet: 50,
    maxBet: 10000,
  },
  {
    id: 2,
    name: "Baccarat VIP",
    game: "Baccarat",
    dealer: "Dealer 11",
    status: "MAINTENANCE",
    minBet: 500,
    maxBet: 50000,
  },
  {
    id: 3,
    name: "Roulette 1",
    game: "Roulette",
    dealer: "Dealer 07",
    status: "OFFLINE",
    minBet: 20,
    maxBet: 5000,
  },
]);

const gameColumns = [
  { title: "ชื่อเกม", dataIndex: "name", key: "name" },
  { title: "รหัส", dataIndex: "code", key: "code", width: 100 },
  { title: "สถานะ", key: "status", width: 120 },
  { title: "จัดการ", key: "action", width: 160 },
];

const tableColumns = [
  { title: "โต๊ะ", dataIndex: "name", key: "name" },
  { title: "เกม", dataIndex: "game", key: "game", width: 140 },
  { title: "ดีลเลอร์", dataIndex: "dealer", key: "dealer", width: 140 },
  { title: "เดิมพันต่ำสุด", dataIndex: "minBet", key: "minBet", width: 140 },
  { title: "เดิมพันสูงสุด", dataIndex: "maxBet", key: "maxBet", width: 140 },
  { title: "สถานะ", key: "status", width: 120 },
  { title: "จัดการ", key: "action", width: 200 },
];

const filteredTables = computed(() => {
  const kw = keyword.value.toLowerCase();

  return tables.value.filter((t) => {
    const kwOk =
      kw === "" ||
      t.name.toLowerCase().includes(kw) ||
      t.game.toLowerCase().includes(kw);

    const statusOk = statusFilter.value === "all"
      ? true
      : t.status === statusFilter.value;

    return kwOk && statusOk;
  });
});

const summary = computed(() => {
  return {
    games: games.value.length,
    tables: tables.value.length,
    live: tables.value.filter((t) => t.status === "LIVE").length,
    maintenance: tables.value.filter((t) => t.status === "MAINTENANCE").length,
  };
});
</script>
