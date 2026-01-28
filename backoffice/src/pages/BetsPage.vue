<template>
  <div>
    <a-page-header
      title="การเดิมพัน"
      sub-title="ตรวจสอบรายการเดิมพัน สถานะการตัดสินผล และการจ่ายเงิน"
    />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="จำนวนเดิมพันวันนี้" :value="summary.totalBets" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="ยอดเดิมพันวันนี้" :value="summary.totalStake" suffix="฿" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="Payout วันนี้" :value="summary.totalPayout" suffix="฿" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="Dispute" :value="summary.disputes" />
        </a-card>
      </a-col>
    </a-row>

    <a-card style="margin-top: 16px" title="รายการเดิมพัน" :loading="loading">
      <!-- Filters -->
      <a-space wrap style="margin-bottom: 12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหา: betId / username / round"
          style="width: 280px"
          allow-clear
        />

        <a-select v-model:value="gameFilter" style="width: 170px">
          <a-select-option value="all">ทุกเกม</a-select-option>
          <a-select-option value="Baccarat">Baccarat</a-select-option>
          <a-select-option value="Roulette">Roulette</a-select-option>
          <a-select-option value="Dragon Tiger">Dragon Tiger</a-select-option>
        </a-select>

        <a-select v-model:value="tableFilter" style="width: 180px">
          <a-select-option value="all">ทุกโต๊ะ</a-select-option>
          <a-select-option value="Baccarat A">Baccarat A</a-select-option>
          <a-select-option value="Roulette 1">Roulette 1</a-select-option>
          <a-select-option value="Dragon Tiger">Dragon Tiger</a-select-option>
        </a-select>

        <a-select v-model:value="statusFilter" style="width: 170px">
          <a-select-option value="all">ทุกสถานะ</a-select-option>
          <a-select-option value="PENDING">PENDING</a-select-option>
          <a-select-option value="SETTLED">SETTLED</a-select-option>
          <a-select-option value="CANCELLED">CANCELLED</a-select-option>
          <a-select-option value="DISPUTE">DISPUTE</a-select-option>
        </a-select>

        <a-range-picker
          v-model:value="dateRange"
          :show-time="{ format: 'HH:mm' }"
          format="YYYY-MM-DD HH:mm"
        />

        <a-button @click="reload" :loading="loading">รีเฟรช</a-button>
      </a-space>

      <!-- Table -->
      <a-table
        :columns="columns"
        :data-source="filteredBets"
        row-key="betId"
        size="middle"
        :pagination="{ pageSize: 10 }"
      >
        <template #bodyCell="{ column, record }">
          <!-- Status -->
          <template v-if="column.key === 'status'">
            <a-tag v-if="record.status === 'PENDING'" color="blue">PENDING</a-tag>
            <a-tag v-else-if="record.status === 'SETTLED'" color="green">SETTLED</a-tag>
            <a-tag v-else-if="record.status === 'CANCELLED'" color="default">CANCELLED</a-tag>
            <a-tag v-else color="red">DISPUTE</a-tag>
          </template>

          <!-- Amount -->
          <template v-else-if="column.key === 'amounts'">
            <div class="amt">
              <div>Stake: <b>{{ record.stake }}</b> ฿</div>
              <div>Win: <b>{{ record.win }}</b> ฿</div>
            </div>
          </template>

          <!-- Action -->
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link" @click="openDetail(record)">ดู</a-button>
              <a-button
                v-if="record.status !== 'DISPUTE'"
                size="small"
                type="link"
                danger
                @click="markDispute(record)"
              >
                ตั้งข้อโต้แย้ง
              </a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- Detail Modal -->
    <a-modal
      v-model:open="detailOpen"
      title="รายละเอียดการเดิมพัน"
      ok-text="ปิด"
      cancel-button-props="{ style: { display: 'none' } }"
      @ok="detailOpen = false"
    >
      <template v-if="selectedBet">
        <a-descriptions bordered size="small" :column="1">
          <a-descriptions-item label="Bet ID">{{ selectedBet.betId }}</a-descriptions-item>
          <a-descriptions-item label="ผู้เล่น">{{ selectedBet.username }}</a-descriptions-item>
          <a-descriptions-item label="เกม">{{ selectedBet.game }}</a-descriptions-item>
          <a-descriptions-item label="โต๊ะ">{{ selectedBet.table }}</a-descriptions-item>
          <a-descriptions-item label="รอบ">{{ selectedBet.roundNo }}</a-descriptions-item>
          <a-descriptions-item label="ประเภทเดิมพัน">{{ selectedBet.betType }}</a-descriptions-item>
          <a-descriptions-item label="เดิมพัน (Stake)">{{ selectedBet.stake }} ฿</a-descriptions-item>
          <a-descriptions-item label="ชนะ (Win)">{{ selectedBet.win }} ฿</a-descriptions-item>
          <a-descriptions-item label="สถานะ">{{ selectedBet.status }}</a-descriptions-item>
          <a-descriptions-item label="เวลา">{{ selectedBet.createdAt }}</a-descriptions-item>
        </a-descriptions>
      </template>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { message } from "ant-design-vue";
import type { Dayjs } from "dayjs";

type BetStatus = "PENDING" | "SETTLED" | "CANCELLED" | "DISPUTE";

type Bet = {
  betId: string;
  username: string;
  game: "Baccarat" | "Roulette" | "Dragon Tiger";
  table: string;
  roundNo: string;
  betType: string; // เช่น PLAYER/BANKER/TIE หรือเลขรูเล็ต ฯลฯ
  stake: number;
  win: number;
  status: BetStatus;
  createdAt: string;
};

const loading = ref(false);
const keyword = ref("");
const gameFilter = ref<"all" | Bet["game"]>("all");
const tableFilter = ref<"all" | string>("all");
const statusFilter = ref<"all" | BetStatus>("all");
const dateRange = ref<[Dayjs, Dayjs] | null>(null);

const bets = ref<Bet[]>([
  {
    betId: "BET-10001",
    username: "player01",
    game: "Baccarat",
    table: "Baccarat A",
    roundNo: "BAC-A-10231",
    betType: "PLAYER",
    stake: 500,
    win: 950,
    status: "SETTLED",
    createdAt: "2026-01-26 10:02",
  },
  {
    betId: "BET-10002",
    username: "player02",
    game: "Roulette",
    table: "Roulette 1",
    roundNo: "ROL-1-8841",
    betType: "17 (RED)",
    stake: 200,
    win: 0,
    status: "SETTLED",
    createdAt: "2026-01-26 09:56",
  },
  {
    betId: "BET-10003",
    username: "player03",
    game: "Baccarat",
    table: "Baccarat A",
    roundNo: "BAC-A-10232",
    betType: "BANKER",
    stake: 1000,
    win: 0,
    status: "PENDING",
    createdAt: "2026-01-26 10:05",
  },
  {
    betId: "BET-10004",
    username: "player04",
    game: "Dragon Tiger",
    table: "Dragon Tiger",
    roundNo: "DT-5531",
    betType: "DRAGON",
    stake: 300,
    win: 0,
    status: "DISPUTE",
    createdAt: "2026-01-26 10:10",
  },
]);

const columns = [
  { title: "Bet ID", dataIndex: "betId", key: "betId", width: 130 },
  { title: "ผู้เล่น", dataIndex: "username", key: "username", width: 140 },
  { title: "เกม", dataIndex: "game", key: "game", width: 130 },
  { title: "โต๊ะ", dataIndex: "table", key: "table", width: 150 },
  { title: "รอบ", dataIndex: "roundNo", key: "roundNo", width: 160 },
  { title: "ประเภทเดิมพัน", dataIndex: "betType", key: "betType" },
  { title: "จำนวนเงิน", key: "amounts", width: 180 },
  { title: "สถานะ", key: "status", width: 120 },
  { title: "เวลา", dataIndex: "createdAt", key: "createdAt", width: 160 },
  { title: "จัดการ", key: "action", width: 150 },
];

const filteredBets = computed(() => {
  const kw = keyword.value.trim().toLowerCase();

  return bets.value.filter((b) => {
    const kwOk =
      kw === "" ||
      b.betId.toLowerCase().includes(kw) ||
      b.username.toLowerCase().includes(kw) ||
      b.roundNo.toLowerCase().includes(kw);

    const gameOk = gameFilter.value === "all" ? true : b.game === gameFilter.value;
    const tableOk = tableFilter.value === "all" ? true : b.table === tableFilter.value;
    const statusOk = statusFilter.value === "all" ? true : b.status === statusFilter.value;

    // dateRange: ตอนนี้ยังไม่ filter จริง (เพราะ mock เป็น string)
    return kwOk && gameOk && tableOk && statusOk;
  });
});

const summary = computed(() => {
  const totalBets = bets.value.length;
  const totalStake = bets.value.reduce((sum, b) => sum + b.stake, 0);
  const totalPayout = bets.value.reduce((sum, b) => sum + b.win, 0);
  const disputes = bets.value.filter((b) => b.status === "DISPUTE").length;
  return { totalBets, totalStake, totalPayout, disputes };
});

/** Detail Modal */
const detailOpen = ref(false);
const selectedBet = ref<Bet | null>(null);

function openDetail(b: Bet) {
  selectedBet.value = b;
  detailOpen.value = true;
}

function markDispute(b: Bet) {
  bets.value = bets.value.map((x) => (x.betId === b.betId ? { ...x, status: "DISPUTE" } : x));
  message.warning(`ตั้งข้อโต้แย้ง: ${b.betId}`);
  // TODO: call API dispute
}

async function reload() {
  loading.value = true;
  try {
    message.success("รีเฟรชข้อมูลเรียบร้อย");
    // TODO: call API /api/v1/bets
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped>
.amt {
  line-height: 1.2;
}
</style>
