<template>
  <div class="wrap">
    <a-descriptions
      bordered
      size="small"
      :column="1"
    >
        <a-descriptions-item label="ID">
            {{ mv?.id ?? "-" }}
        </a-descriptions-item>

        <a-descriptions-item label="Name">
            {{ mv?.name ?? "-" }}
        </a-descriptions-item>

        <a-descriptions-item label="Username">
            <a-space>
            <span>{{ mv?.username ?? "-" }}</span>
            <a-button
                v-if="mv?.username"
                size="small"
                type="link"
                @click="copy(mv.username)"
            >
                คัดลอก
            </a-button>
            </a-space>
        </a-descriptions-item>

        <a-descriptions-item label="Role">
            <a-tag v-if="roleLabel" :color="roleColor">
            {{ roleLabel }}
            </a-tag>
            <span v-else>-</span>
        </a-descriptions-item>

        <a-descriptions-item label="Status">
            <a-tag v-if="mv?.status === 'active'" color="green">ACTIVE</a-tag>
            <a-tag v-else-if="mv?.status === 'suspended'" color="red">SUSPENDED</a-tag>
            <span v-else>-</span>
        </a-descriptions-item>

        <a-descriptions-item label="Last Login">
            {{ formatDate(mv?.login_last_at) }}
        </a-descriptions-item>

        <a-descriptions-item label="Last IP">
            {{ mv?.login_last_ip ?? "-" }}
        </a-descriptions-item>

        <a-descriptions-item label="Created At">
            {{ formatDate(mv?.created_at) }}
        </a-descriptions-item>

        <a-descriptions-item label="Updated At">
            {{ formatDate(mv?.updated_at) }}
        </a-descriptions-item>

    </a-descriptions>

    <a-alert
      class="note"
      type="info"
      show-icon
      message="หมายเหตุ"
      description="หน้านี้เป็นการแสดงผลข้อมูลเท่านั้น (Preview) และจะไม่แสดงรหัสผ่าน"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { message } from "ant-design-vue";

type PrimaryRole = {
  ID?: number;
  Name?: string;
  Code?: string;
};

export type AdminPreviewValue = {
  id?: number;
  name?: string;
  username?: string;
  email?: string;
  status?: "active" | "suspended";
  created_at?: string;
  updated_at?: string;
  login_last_at?: string;
  login_last_ip?: string;

  // บาง backend ส่ง role object
  primary_role?: PrimaryRole;
};

const props = defineProps<{
  modelValue: AdminPreviewValue | null;
}>();

const mv = computed(() => props.modelValue);


function formatDate(v?: string | null) {
  if (!v) return "-";
  const d = new Date(v);
  if (isNaN(d.getTime())) return "-";

  return d.toLocaleString("th-TH", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

const roleLabel = computed(() => {
    const code = mv.value?.primary_role?.Code;
    const name = mv.value?.primary_role?.Name;
    const role = mv.value?.primary_role?.Code;

    // priority: PrimaryRole.code > PrimaryRole.name > role(string)
    if (code === "superAdmin") return "superAdmin";
    if (code) return code;

    if (name) return name;

    if (role === "superAdmin") return "superAdmin";
    if (role === "admin") return "admin";
    if (role === "other") return "other";
    if (role) return role;

    return "";
});

const roleColor = computed(() => {
  const label = roleLabel.value.toLowerCase();
  if (label.includes("superadmin")) return "gold";
  if (label.includes("superadmin")) return "gold";
  if (label.includes("admin")) return "blue";
  if (label.includes("other")) return "purple";
  return "default";
});

async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    message.success("คัดลอกแล้ว");
  } catch {
    message.error("คัดลอกไม่สำเร็จ");
  }
}
</script>

<style scoped>
.wrap {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.note {
  margin-top: 8px;
}
</style>
