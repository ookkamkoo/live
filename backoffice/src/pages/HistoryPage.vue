<template>
  <div>
    <a-page-header
      title="ประวัติการใช้งาน"
      sub-title="บันทึกกิจกรรมทั้งหมดของระบบ (Audit Log)"
    />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="กิจกรรมวันนี้" :value="summary.today" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="การเงิน" :value="summary.finance" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="Live / Stream" :value="summary.stream" />
        </a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card>
          <a-statistic title="System / Admin" :value="summary.system" />
        </a-card>
      </a-col>
    </a-row>

    <a-card style="margin-top:16px" title="รายการกิจกรรม" :loading="loading">
      <!-- Filters -->
      <a-space wrap style="margin-bottom:12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหา: ผู้ใช้ / action / ip"
          style="width:260px"
          allow-clear
        />

        <a-select v-model:value="typeFilter" style="width:180px">
          <a-select-option value="all">ทุกประเภท</a-select-option>
          <a-select-option value="login">Login</a-select-option>
          <a-select-option value="finance">Finance</a-select-option>
          <a-select-option value="stream">Stream</a-select-option>
          <a-select-option value="system">System</a-select-option>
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
        :data-source="filteredLogs"
        row-key="id"
        size="middle"
        :pagination="{ pageSize: 10 }"
      >
        <template #bodyCell="{ column, record }">
          <!-- Type -->
          <template v-if="column.key === 'type'">
            <a-tag v-if="record.type === 'login'" color="green">LOGIN</a-tag>
            <a-tag v-else-if="record.type === 'finance'" color="gold">FINANCE</a-tag>
            <a-tag v-else-if="record.type === 'stream'" color="blue">STREAM</a-tag>
            <a-tag v-else color="default">SYSTEM</a-tag>
          </template>

          <!-- Action -->
          <template v-else-if="column.key === 'action'">
            <span>{{ record.action }}</span>
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import type { Dayjs } from "dayjs";
import { message } from "ant-design-vue";

type LogType = "login" | "finance" | "stream" | "system";

type Log = {
  id: number;
  time: string;
  user: string;
  type: LogType;
  action: string;
  ip: string;
};

const loading = ref(false);
const keyword = ref("");
const typeFilter = ref<"all" | LogType>("all");
const dateRange = ref<[Dayjs, Dayjs] | null>(null);

const logs = ref<Log[]>([
  {
    id: 1,
    time: "2026-01-26 10:12",
    user: "admin",
    type: "login",
    action: "Admin login",
    ip: "203.0.113.10",
  },
  {
    id: 2,
    time: "2026-01-26 10:20",
    user: "finance01",
    type: "finance",
    action: "Approve withdraw #10231",
    ip: "203.0.113.22",
  },
  {
    id: 3,
    time: "2026-01-26 10:28",
    user: "moderator",
    type: "stream",
    action: "Restart stream Baccarat A",
    ip: "203.0.113.45",
  },
  {
    id: 4,
    time: "2026-01-26 10:35",
    user: "admin",
    type: "system",
    action: "Update system settings",
    ip: "203.0.113.10",
  },
]);

const columns = [
  { title: "เวลา", dataIndex: "time", key: "time", width: 170 },
  { title: "ผู้ใช้", dataIndex: "user", key: "user", width: 140 },
  { title: "ประเภท", key: "type", width: 120 },
  { title: "เหตุการณ์", dataIndex: "action", key: "action" },
  { title: "IP", dataIndex: "ip", key: "ip", width: 150 },
];

const filteredLogs = computed(() => {
  const kw = keyword.value.toLowerCase();

  return logs.value.filter((l) => {
    const kwOk =
      kw === "" ||
      l.user.toLowerCase().includes(kw) ||
      l.action.toLowerCase().includes(kw) ||
      l.ip.includes(kw);

    const typeOk = typeFilter.value === "all" ? true : l.type === typeFilter.value;

    // dateRange ยังไม่ filter จริง (mock data)
    return kwOk && typeOk;
  });
});

const summary = computed(() => {
  const today = logs.value.length;
  const finance = logs.value.filter((l) => l.type === "finance").length;
  const stream = logs.value.filter((l) => l.type === "stream").length;
  const system = logs.value.filter((l) => l.type === "system").length;

  return { today, finance, stream, system };
});

function reload() {
  loading.value = true;
  try {
    message.success("รีเฟรชข้อมูลเรียบร้อย");
    // TODO: call API /api/v1/audit-logs
  } finally {
    loading.value = false;
  }
}
</script>
