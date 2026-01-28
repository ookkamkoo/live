<template>
  <div>
    <a-page-header title="ดีลเลอร์" sub-title="จัดการดีลเลอร์ กะทำงาน และการผูกโต๊ะ" />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="ดีลเลอร์ทั้งหมด" :value="summary.total" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="Online" :value="summary.online" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="พัก (Break)" :value="summary.break" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="Offline" :value="summary.offline" />
        </a-card>
      </a-col>
    </a-row>

    <a-card style="margin-top: 16px" title="รายการดีลเลอร์" :loading="loading">
      <!-- Filters -->
      <a-space wrap style="margin-bottom: 12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหา: ชื่อ/รหัส/โต๊ะ"
          style="width: 260px"
          allow-clear
        />

        <a-select v-model:value="statusFilter" style="width: 170px">
          <a-select-option value="all">ทุกสถานะ</a-select-option>
          <a-select-option value="ONLINE">ONLINE</a-select-option>
          <a-select-option value="BREAK">BREAK</a-select-option>
          <a-select-option value="OFFLINE">OFFLINE</a-select-option>
        </a-select>

        <a-select v-model:value="shiftFilter" style="width: 170px">
          <a-select-option value="all">ทุกกะ</a-select-option>
          <a-select-option value="morning">เช้า</a-select-option>
          <a-select-option value="afternoon">บ่าย</a-select-option>
          <a-select-option value="night">ดึก</a-select-option>
        </a-select>

        <a-button @click="reload" :loading="loading">รีเฟรช</a-button>
        <a-button type="primary" @click="onCreate">เพิ่มดีลเลอร์</a-button>
      </a-space>

      <!-- Table -->
      <a-table
        :columns="columns"
        :data-source="filtered"
        row-key="id"
        size="middle"
        :pagination="{ pageSize: 8 }"
      >
        <template #bodyCell="{ column, record }">
          <!-- Status Tag -->
          <template v-if="column.key === 'status'">
            <a-tag v-if="record.status === 'ONLINE'" color="green">ONLINE</a-tag>
            <a-tag v-else-if="record.status === 'BREAK'" color="gold">BREAK</a-tag>
            <a-tag v-else color="default">OFFLINE</a-tag>
          </template>

          <!-- Performance -->
          <template v-else-if="column.key === 'kpi'">
            <a-tag v-if="record.kpi === 'good'" color="green">GOOD</a-tag>
            <a-tag v-else-if="record.kpi === 'warn'" color="gold">WARN</a-tag>
            <a-tag v-else color="red">BAD</a-tag>
          </template>

          <!-- Actions -->
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link" @click="onView(record)">ดู</a-button>
              <a-button size="small" type="link" @click="openAssign(record)">มอบหมายโต๊ะ</a-button>

              <a-button
                v-if="record.status !== 'BREAK'"
                size="small"
                type="link"
                @click="setBreak(record)"
              >
                พัก
              </a-button>

              <a-button
                v-else
                size="small"
                type="link"
                @click="resumeWork(record)"
              >
                กลับมาทำงาน
              </a-button>

              <a-popconfirm
                title="ต้องการบังคับออกจากระบบใช่ไหม?"
                ok-text="ยืนยัน"
                cancel-text="ยกเลิก"
                @confirm="forceLogout(record)"
              >
                <a-button size="small" type="link" danger>บังคับออก</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- Assign Table Modal -->
    <a-modal
      v-model:open="assignOpen"
      title="มอบหมายโต๊ะให้ดีลเลอร์"
      ok-text="บันทึก"
      cancel-text="ยกเลิก"
      :confirm-loading="assignSaving"
      @ok="saveAssign"
    >
      <div style="margin-bottom: 10px">
        <b>ดีลเลอร์:</b> {{ selectedDealer?.code }} - {{ selectedDealer?.name }}
      </div>

      <a-form layout="vertical">
        <a-form-item label="เลือกโต๊ะ">
          <a-select v-model:value="assignTableId" placeholder="เลือกโต๊ะ">
            <a-select-option v-for="t in tableOptions" :key="t.id" :value="t.id">
              {{ t.name }} ({{ t.game }})
            </a-select-option>
          </a-select>
        </a-form-item>

        <a-form-item label="หมายเหตุ (ถ้ามี)">
          <a-input v-model:value="assignNote" placeholder="เช่น สลับกะ / เปลี่ยนโต๊ะด่วน" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { message } from "ant-design-vue";

type DealerStatus = "ONLINE" | "BREAK" | "OFFLINE";
type Shift = "morning" | "afternoon" | "night";
type KPI = "good" | "warn" | "bad";

type Dealer = {
  id: number;
  code: string;
  name: string;
  status: DealerStatus;
  shift: Shift;
  tableName?: string;
  kpi: KPI;
  lastSeen: string;
};

type TableOption = {
  id: number;
  name: string;
  game: string;
};

const loading = ref(false);
const keyword = ref("");
const statusFilter = ref<"all" | DealerStatus>("all");
const shiftFilter = ref<"all" | Shift>("all");

const dealers = ref<Dealer[]>([
  {
    id: 1,
    code: "DL001",
    name: "Dealer 01",
    status: "ONLINE",
    shift: "morning",
    tableName: "Baccarat A",
    kpi: "good",
    lastSeen: "2026-01-26 10:45",
  },
  {
    id: 2,
    code: "DL007",
    name: "Dealer 07",
    status: "BREAK",
    shift: "afternoon",
    tableName: "Roulette 1",
    kpi: "warn",
    lastSeen: "2026-01-26 10:30",
  },
  {
    id: 3,
    code: "DL011",
    name: "Dealer 11",
    status: "OFFLINE",
    shift: "night",
    tableName: "",
    kpi: "bad",
    lastSeen: "2026-01-26 09:10",
  },
]);

const tableOptions = ref<TableOption[]>([
  { id: 1, name: "Baccarat A", game: "Baccarat" },
  { id: 2, name: "Baccarat VIP", game: "Baccarat" },
  { id: 3, name: "Roulette 1", game: "Roulette" },
  { id: 4, name: "Dragon Tiger", game: "Dragon Tiger" },
]);

const columns = [
  { title: "รหัส", dataIndex: "code", key: "code", width: 110 },
  { title: "ชื่อ", dataIndex: "name", key: "name" },
  { title: "กะ", dataIndex: "shift", key: "shift", width: 110 },
  { title: "โต๊ะ", dataIndex: "tableName", key: "tableName", width: 160 },
  { title: "สถานะ", key: "status", width: 120 },
  { title: "KPI", key: "kpi", width: 100 },
  { title: "ล่าสุด", dataIndex: "lastSeen", key: "lastSeen", width: 170 },
  { title: "จัดการ", key: "action", width: 320 },
];

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase();

  return dealers.value.filter((d) => {
    const kwOk =
      kw === "" ||
      d.code.toLowerCase().includes(kw) ||
      d.name.toLowerCase().includes(kw) ||
      (d.tableName || "").toLowerCase().includes(kw);

    const statusOk = statusFilter.value === "all" ? true : d.status === statusFilter.value;
    const shiftOk = shiftFilter.value === "all" ? true : d.shift === shiftFilter.value;

    return kwOk && statusOk && shiftOk;
  });
});

const summary = computed(() => {
  const total = dealers.value.length;
  const online = dealers.value.filter((d) => d.status === "ONLINE").length;
  const brk = dealers.value.filter((d) => d.status === "BREAK").length;
  const offline = dealers.value.filter((d) => d.status === "OFFLINE").length;
  return { total, online, break: brk, offline };
});

function onView(d: Dealer) {
  message.info(`ดูข้อมูลดีลเลอร์: ${d.code}`);
}

function onCreate() {
  message.info("TODO: เพิ่มดีลเลอร์ (เปิดฟอร์ม/โมดัล)");
}

function setBreak(d: Dealer) {
  dealers.value = dealers.value.map((x) => (x.id === d.id ? { ...x, status: "BREAK" } : x));
  message.success(`${d.code} เปลี่ยนเป็นพัก`);
}

function resumeWork(d: Dealer) {
  dealers.value = dealers.value.map((x) => (x.id === d.id ? { ...x, status: "ONLINE" } : x));
  message.success(`${d.code} กลับมาทำงาน`);
}

function forceLogout(d: Dealer) {
  dealers.value = dealers.value.map((x) => (x.id === d.id ? { ...x, status: "OFFLINE" } : x));
  message.success(`บังคับออก: ${d.code}`);
  // TODO: call API force logout
}

/** Assign Table Modal */
const assignOpen = ref(false);
const assignSaving = ref(false);
const selectedDealer = ref<Dealer | null>(null);
const assignTableId = ref<number | null>(null);
const assignNote = ref("");

function openAssign(d: Dealer) {
  selectedDealer.value = d;
  assignTableId.value = null;
  assignNote.value = "";
  assignOpen.value = true;
}

async function saveAssign() {
  if (!selectedDealer.value) return;
  if (!assignTableId.value) {
    message.error("กรุณาเลือกโต๊ะ");
    return;
  }

  assignSaving.value = true;
  try {
    const t = tableOptions.value.find((x) => x.id === assignTableId.value);
    if (!t) {
      message.error("ไม่พบโต๊ะที่เลือก");
      return;
    }

    dealers.value = dealers.value.map((x) =>
      x.id === selectedDealer.value!.id
        ? {
            ...x,
            tableName: t.name,
            status: x.status === "OFFLINE" ? "ONLINE" : x.status,
            lastSeen: new Date().toISOString().slice(0, 16).replace("T", " "),
          }
        : x
    );

    message.success("มอบหมายโต๊ะเรียบร้อย");
    assignOpen.value = false;

    // TODO: call API assign dealer -> table
    // await http.post("/api/v1/dealers/assign", { dealerId, tableId, note })
  } finally {
    assignSaving.value = false;
  }
}

async function reload() {
  loading.value = true;
  try {
    // TODO: call API /api/v1/dealers
    message.success("รีเฟรชข้อมูลเรียบร้อย");
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  // init
});
</script>
