<template>
  <div>
    <a-page-header title="โต๊ะถ่ายทอดสด" sub-title="จัดการห้อง/โต๊ะที่กำลัง Live และสถานะสตรีม" />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="โต๊ะทั้งหมด" :value="summary.total" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="LIVE" :value="summary.live" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="OFFLINE" :value="summary.offline" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="MAINTENANCE" :value="summary.maintenance" />
        </a-card>
      </a-col>
    </a-row>

    <a-card style="margin-top: 16px" :loading="loading" title="รายการโต๊ะ">
      <!-- Filters -->
      <a-space wrap style="margin-bottom: 12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหาโต๊ะ / ดีลเลอร์"
          style="width: 260px"
          allow-clear
        />

        <a-select v-model:value="gameFilter" style="width: 180px">
          <a-select-option value="all">ทุกเกม</a-select-option>
          <a-select-option value="Baccarat">Baccarat</a-select-option>
          <a-select-option value="Roulette">Roulette</a-select-option>
          <a-select-option value="Dragon Tiger">Dragon Tiger</a-select-option>
        </a-select>

        <a-select v-model:value="statusFilter" style="width: 180px">
          <a-select-option value="all">ทุกสถานะ</a-select-option>
          <a-select-option value="LIVE">LIVE</a-select-option>
          <a-select-option value="OFFLINE">OFFLINE</a-select-option>
          <a-select-option value="MAINTENANCE">MAINTENANCE</a-select-option>
        </a-select>

        <a-button @click="reload" :loading="loading">รีเฟรช</a-button>
      </a-space>

      <!-- Table -->
      <a-table
        :columns="columns"
        :data-source="filteredRooms"
        row-key="id"
        size="middle"
        :pagination="{ pageSize: 8 }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag v-if="record.status === 'LIVE'" color="green">LIVE</a-tag>
            <a-tag v-else-if="record.status === 'OFFLINE'" color="default">OFFLINE</a-tag>
            <a-tag v-else color="orange">MAINTENANCE</a-tag>
          </template>

          <template v-else-if="column.key === 'quality'">
            <a-tag v-if="record.quality === 'good'" color="green">GOOD</a-tag>
            <a-tag v-else-if="record.quality === 'warn'" color="gold">WARN</a-tag>
            <a-tag v-else color="red">BAD</a-tag>
          </template>

          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link" @click="onView(record)">ดู</a-button>
              <a-button size="small" type="link" @click="onControl(record)">ควบคุม</a-button>
              <a-popconfirm
                title="ต้องการปิดโต๊ะนี้ใช่ไหม?"
                ok-text="ปิดโต๊ะ"
                cancel-text="ยกเลิก"
                @confirm="onStop(record)"
              >
                <a-button size="small" type="link" danger>ปิดโต๊ะ</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { message } from "ant-design-vue";

type RoomStatus = "LIVE" | "OFFLINE" | "MAINTENANCE";
type StreamQuality = "good" | "warn" | "bad";

type Room = {
  id: number;
  name: string;
  game: "Baccarat" | "Roulette" | "Dragon Tiger";
  dealer: string;
  viewers: number;
  status: RoomStatus;
  quality: StreamQuality;
  updatedAt: string;
};

const loading = ref(false);
const keyword = ref("");
const gameFilter = ref<"all" | Room["game"]>("all");
const statusFilter = ref<"all" | RoomStatus>("all");

const rooms = ref<Room[]>([
  {
    id: 1,
    name: "Baccarat A",
    game: "Baccarat",
    dealer: "Dealer 01",
    viewers: 128,
    status: "LIVE",
    quality: "good",
    updatedAt: "2026-01-26 10:42",
  },
  {
    id: 2,
    name: "Roulette 1",
    game: "Roulette",
    dealer: "Dealer 07",
    viewers: 64,
    status: "LIVE",
    quality: "warn",
    updatedAt: "2026-01-26 10:41",
  },
  {
    id: 3,
    name: "Dragon Tiger",
    game: "Dragon Tiger",
    dealer: "Dealer 03",
    viewers: 39,
    status: "OFFLINE",
    quality: "bad",
    updatedAt: "2026-01-26 09:58",
  },
  {
    id: 4,
    name: "Baccarat VIP",
    game: "Baccarat",
    dealer: "Dealer 11",
    viewers: 0,
    status: "MAINTENANCE",
    quality: "good",
    updatedAt: "2026-01-26 08:10",
  },
]);

const columns = [
  { title: "โต๊ะ", dataIndex: "name", key: "name" },
  { title: "เกม", dataIndex: "game", key: "game", width: 140 },
  { title: "ดีลเลอร์", dataIndex: "dealer", key: "dealer", width: 150 },
  { title: "ผู้ชม", dataIndex: "viewers", key: "viewers", width: 90 },
  { title: "คุณภาพสตรีม", key: "quality", width: 130 },
  { title: "สถานะ", key: "status", width: 120 },
  { title: "อัปเดตล่าสุด", dataIndex: "updatedAt", key: "updatedAt", width: 170 },
  { title: "จัดการ", key: "action", width: 220 },
];

const filteredRooms = computed(() => {
  const kw = keyword.value.trim().toLowerCase();

  return rooms.value.filter((r) => {
    const kwOk =
      kw === "" ||
      r.name.toLowerCase().includes(kw) ||
      r.dealer.toLowerCase().includes(kw);

    const gameOk = gameFilter.value === "all" ? true : r.game === gameFilter.value;
    const statusOk = statusFilter.value === "all" ? true : r.status === statusFilter.value;

    return kwOk && gameOk && statusOk;
  });
});

const summary = computed(() => {
  const total = rooms.value.length;
  const live = rooms.value.filter((r) => r.status === "LIVE").length;
  const offline = rooms.value.filter((r) => r.status === "OFFLINE").length;
  const maintenance = rooms.value.filter((r) => r.status === "MAINTENANCE").length;

  return { total, live, offline, maintenance };
});

function onView(room: Room) {
  message.info(`ดูสตรีม: ${room.name}`);
  // TODO: router.push(`/rooms/${room.id}`) หรือเปิด modal preview
}

function onControl(room: Room) {
  message.info(`ควบคุมโต๊ะ: ${room.name}`);
  // TODO: ไปหน้า control panel เช่น /rooms/:id/control
}

function onStop(room: Room) {
  message.success(`สั่งปิดโต๊ะ: ${room.name}`);

  const idx = rooms.value.findIndex((x) => x.id === room.id);
  if (idx === -1) return;

  const current = rooms.value[idx];
  if (!current) return; // ✅ TS จะรู้ว่าไม่ใช่ undefined แล้ว

  rooms.value[idx] = {
    ...current,
    status: "OFFLINE",
    viewers: 0,
    updatedAt: new Date().toISOString().slice(0, 16).replace("T", " "),
  };
}


async function reload() {
  loading.value = true;
  try {
    // TODO: call API /api/v1/rooms
    // const { data } = await http.get("/api/v1/rooms")
    // rooms.value = data.data
    message.success("รีเฟรชข้อมูลเรียบร้อย");
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  // init
});
</script>

<style scoped>
.sub {
  margin-top: 6px;
  opacity: 0.7;
  font-size: 12px;
}
</style>
