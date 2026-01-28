<template>
  <div>
    <a-page-header
      title="รอบเกม & ผล"
      sub-title="ตรวจสอบรอบเกม ผลลัพธ์ และสถานะการคำนวณ"
    />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="รอบทั้งหมดวันนี้" :value="summary.total" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="กำลังเปิดรอบ" :value="summary.open" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="คำนวณแล้ว" :value="summary.settled" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="มีปัญหา" :value="summary.issue" />
        </a-card>
      </a-col>
    </a-row>

    <a-card style="margin-top:16px" title="รายการรอบเกม" :loading="loading">
      <!-- Filters -->
      <a-space wrap style="margin-bottom:12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหาโต๊ะ / รอบ / ดีลเลอร์"
          style="width:260px"
          allow-clear
        />

        <a-select v-model:value="gameFilter" style="width:180px">
          <a-select-option value="all">ทุกเกม</a-select-option>
          <a-select-option value="Baccarat">Baccarat</a-select-option>
          <a-select-option value="Roulette">Roulette</a-select-option>
          <a-select-option value="Dragon Tiger">Dragon Tiger</a-select-option>
        </a-select>

        <a-select v-model:value="statusFilter" style="width:180px">
          <a-select-option value="all">ทุกสถานะ</a-select-option>
          <a-select-option value="OPEN">OPEN</a-select-option>
          <a-select-option value="CLOSED">CLOSED</a-select-option>
          <a-select-option value="SETTLED">SETTLED</a-select-option>
        </a-select>

        <a-button @click="reload" :loading="loading">รีเฟรช</a-button>
      </a-space>

      <!-- Table -->
      <a-table
        :columns="columns"
        :data-source="filteredRounds"
        row-key="id"
        size="middle"
        :pagination="{ pageSize: 8 }"
      >
        <template #bodyCell="{ column, record }">
          <!-- Status -->
          <template v-if="column.key === 'status'">
            <a-tag v-if="record.status === 'OPEN'" color="blue">OPEN</a-tag>
            <a-tag v-else-if="record.status === 'CLOSED'" color="gold">CLOSED</a-tag>
            <a-tag v-else-if="record.status === 'SETTLED'" color="green">SETTLED</a-tag>
            <a-tag v-else color="red">ISSUE</a-tag>
          </template>

          <!-- Result -->
          <template v-else-if="column.key === 'result'">
            <a-tag color="purple">{{ record.result }}</a-tag>
          </template>

          <!-- Action -->
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link" @click="onView(record)">
                ดูรายละเอียด
              </a-button>
              <a-button
                v-if="record.status !== 'SETTLED'"
                size="small"
                type="link"
                danger
                @click="onFlag(record)"
              >
                แจ้งปัญหา
              </a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { message } from "ant-design-vue";

type RoundStatus = "OPEN" | "CLOSED" | "SETTLED" | "ISSUE";

type Round = {
  id: number;
  roundNo: string;
  game: "Baccarat" | "Roulette" | "Dragon Tiger";
  table: string;
  dealer: string;
  result: string;
  status: RoundStatus;
  startedAt: string;
  endedAt?: string;
};

const loading = ref(false);
const keyword = ref("");
const gameFilter = ref<"all" | Round["game"]>("all");
const statusFilter = ref<"all" | RoundStatus>("all");

const rounds = ref<Round[]>([
  {
    id: 1,
    roundNo: "BAC-A-10231",
    game: "Baccarat",
    table: "Baccarat A",
    dealer: "Dealer 01",
    result: "PLAYER",
    status: "SETTLED",
    startedAt: "2026-01-26 10:01",
    endedAt: "2026-01-26 10:03",
  },
  {
    id: 2,
    roundNo: "BAC-A-10232",
    game: "Baccarat",
    table: "Baccarat A",
    dealer: "Dealer 01",
    result: "-",
    status: "OPEN",
    startedAt: "2026-01-26 10:04",
  },
  {
    id: 3,
    roundNo: "ROL-1-8841",
    game: "Roulette",
    table: "Roulette 1",
    dealer: "Dealer 07",
    result: "17 (RED)",
    status: "CLOSED",
    startedAt: "2026-01-26 09:55",
    endedAt: "2026-01-26 09:58",
  },
]);

const columns = [
  { title: "รอบ", dataIndex: "roundNo", key: "roundNo", width: 170 },
  { title: "เกม", dataIndex: "game", key: "game", width: 140 },
  { title: "โต๊ะ", dataIndex: "table", key: "table", width: 150 },
  { title: "ดีลเลอร์", dataIndex: "dealer", key: "dealer", width: 140 },
  { title: "ผล", key: "result", width: 140 },
  { title: "สถานะ", key: "status", width: 120 },
  { title: "เริ่ม", dataIndex: "startedAt", key: "startedAt", width: 160 },
  { title: "จบ", dataIndex: "endedAt", key: "endedAt", width: 160 },
  { title: "จัดการ", key: "action", width: 160 },
];

const filteredRounds = computed(() => {
  const kw = keyword.value.toLowerCase();

  return rounds.value.filter((r) => {
    const kwOk =
      kw === "" ||
      r.roundNo.toLowerCase().includes(kw) ||
      r.table.toLowerCase().includes(kw) ||
      r.dealer.toLowerCase().includes(kw);

    const gameOk = gameFilter.value === "all" ? true : r.game === gameFilter.value;
    const statusOk = statusFilter.value === "all" ? true : r.status === statusFilter.value;

    return kwOk && gameOk && statusOk;
  });
});

const summary = computed(() => {
  const total = rounds.value.length;
  const open = rounds.value.filter((r) => r.status === "OPEN").length;
  const settled = rounds.value.filter((r) => r.status === "SETTLED").length;
  const issue = rounds.value.filter((r) => r.status === "ISSUE").length;

  return { total, open, settled, issue };
});

function onView(r: Round) {
  message.info(`ดูรายละเอียดรอบ: ${r.roundNo}`);
  // TODO: เปิด modal รายละเอียด + เดิมพันในรอบ
}

function onFlag(r: Round) {
  message.warning(`แจ้งปัญหารอบ: ${r.roundNo}`);
  // TODO: call API flag issue
}

function reload() {
  loading.value = true;
  try {
    message.success("รีเฟรชข้อมูลเรียบร้อย");
  } finally {
    loading.value = false;
  }
}
</script>
