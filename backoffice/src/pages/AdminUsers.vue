<template>
  <div>
    <a-page-header
      title="ผู้ดูแล"
      sub-title="จัดการบัญชีผู้ดูแลและสิทธิ์การเข้าถึงระบบ"
    />

    <!-- Summary -->
    <a-row :gutter="[16, 16]">
      <a-col :xs="24" :sm="12" :md="6">
        <a-card><a-statistic title="ผู้ดูแลทั้งหมด" :value="summary.total" /></a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card><a-statistic title="Active" :value="summary.active" /></a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card><a-statistic title="Suspended" :value="summary.suspended" /></a-card>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <a-card><a-statistic title="สร้างวันนี้" :value="summary.today" /></a-card>
      </a-col>
    </a-row>

    <a-card style="margin-top:16px" title="รายชื่อผู้ดูแล" :loading="loading">
      <!-- Filters -->
      <a-space wrap style="margin-bottom:12px">
        <a-input
          v-model:value="keyword"
          placeholder="ค้นหา name / id"
          style="width:300px"
          allow-clear
        />

        <a-select v-model:value="statusFilter" style="width:180px">
          <a-select-option value="all">ทุกสถานะ</a-select-option>
          <a-select-option value="active">Active</a-select-option>
          <a-select-option value="suspended">Suspended</a-select-option>
        </a-select>

        <a-select v-model:value="roleFilter" style="width:200px">
          <a-select-option value="all">ทุกสิทธิ์</a-select-option>
          <a-select-option value="owner">Owner</a-select-option>
          <a-select-option value="admin">Admin</a-select-option>
          <a-select-option value="moderator">Moderator</a-select-option>
        </a-select>

        <a-button @click="reload" :loading="loading">รีเฟรช</a-button>
        <a-button type="primary" @click="openCreate">เพิ่มผู้ดูแล</a-button>
      </a-space>

      <!-- Table -->
      <a-table
        :columns="columns"
        :data-source="filteredAdmins"
        row-key="id"
        size="middle"
        :pagination="{ pageSize: 10 }"
      >
        <template #bodyCell="{ column, record }">
          <!-- Role -->
          <template v-if="column.key === 'role'">
            <a-tag v-if="record.primary_role.Code === 'superAdmin'" color="gold">Super Admin</a-tag>
            <a-tag v-else-if="record.role === 'admin'" color="blue">Admin</a-tag>
            <a-tag v-else color="purple">other</a-tag>
          </template>

          <!-- Status -->
          <template v-else-if="column.key === 'status'">
            <div>
                <a-switch
                    :checked="record.status === 'active'"
                    checked-children="Active"
                    un-checked-children="Suspended"
                    @change="(checked: boolean) => onToggleStatus(record, checked)"
                />
            </div>
          </template>
          <!-- Actions -->
           <template v-else-if="column.key === 'permission'">
              <a-button size="primary" class="btn-preview-permission" @click="openView(record)" ghost>ดูสิทธ์</a-button>
           </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button size="primary" class="btn-preview" @click="openView(record)" ghost>ดูข้อมูล</a-button>
              <a-button type="primary" class="btn-edit" @click="openEdit(record)" ghost>แก้ไข</a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <!-- Modal -->
    <a-modal
      v-model:open="formOpen"
      :title="editing ? 'แก้ไขผู้ดูแล' : 'เพิ่มผู้ดูแล'"
      ok-text="บันทึก"
      cancel-text="ยกเลิก"
      :confirm-loading="saving"
      @ok="submitForm"
    >
      <UserForm v-model:model-value="formValue" :mode="editing ? 'edit' : 'create'" />
    </a-modal>

    <a-modal
      v-model:open="previewOpen"
      title="รายละเอียดผู้ดูเเลระบบ"
      ok-text="บันทึก"
      cancel-text="ยกเลิก"
      :confirm-loading="saving"
    >
      <previewAdmin v-model:model-value="dataPreview"/>
    </a-modal>

  </div>
</template>

<script setup lang="ts">
import { computed, ref,onMounted } from "vue";
import { message, Modal, type TableColumnsType } from "ant-design-vue";
import UserForm, { type AdminFormValue } from "@/components/form/UserForm.vue";
import previewAdmin from "@/components/preview/adminPreview.vue";
import { getAdmins,changeStatus } from "@/services/adminServices";

type AdminRole = "owner" | "admin" | "moderator";
type AdminStatus = "active" | "suspended";

type AdminUser = {
  id: number;
  name: string;
  username: string;
  password: string;
  role: AdminRole;
  status: AdminStatus;
  createdAt: string;
};

const loading = ref(false);
const saving = ref(false);

const keyword = ref("");
const dataPreview = ref({});
const statusFilter = ref<"all" | AdminStatus>("all");
const roleFilter = ref<"all" | AdminRole>("all");

const admins = ref<any[]>([]);

const columns: TableColumnsType<AdminUser> = [
  { title: "ID", dataIndex: "id", key: "id", width: 80 },
  { title: "Name", dataIndex: "name", key: "name", width: 160 },
  { title: "Role", key: "role", width: 130 },
  { title: "Permission", key: "permission", width: 130 },
  { title: "Status", key: "status", width: 130 },
  { title: "จัดการ", key: "action", width: 220 },
];

const filteredAdmins = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  return admins.value.filter((a) => {
    const kwOk =
      kw === "" ||
      a.username.toLowerCase().includes(kw) ||
      a.email.toLowerCase().includes(kw) ||
      a.id.toString().includes(kw);

    const statusOk = statusFilter.value === "all" ? true : a.status === statusFilter.value;
    const roleOk = roleFilter.value === "all" ? true : a.role === roleFilter.value;

    return kwOk && statusOk && roleOk;
  });
});

const summary = computed(() => {
  const total = admins.value.length;
  const active = admins.value.filter((x) => x.status === "active").length;
  const suspended = admins.value.filter((x) => x.status === "suspended").length;

  const todayStr = "2026-01-28"; // demo
  const today = admins.value.filter((x) => (x.createdAt ?? "").startsWith(todayStr)).length;

  return { total, active, suspended, today };
});

/** modal + form */
const formOpen = ref(false);
const previewOpen = ref(false);
const editing = ref<AdminUser | null>(null);

const emptyForm = (): AdminFormValue => ({
  name: "",
  username:"",
  password:"",
  role: "admin",
  status: "active",
});

const formValue = ref<AdminFormValue>(emptyForm());

function openCreate() {
  editing.value = null;
  formValue.value = emptyForm();
  formOpen.value = true;
}

function openEdit(a: AdminUser) {
  editing.value = a;
  formValue.value = {
    name: a.name,
    username: a.username,
    password: a.password,
    role: a.role,
    status: a.status,
  };
  formOpen.value = true;
}

async function submitForm() {
  const v = formValue.value;

  if (!v.name.trim()) return message.error("กรุณากรอก name");

  saving.value = true;
  try {
    if (editing.value) {
      admins.value = admins.value.map((x) =>
        x.id === editing.value!.id ? { ...x, ...v } : x
      );
      message.success("บันทึกการแก้ไขเรียบร้อย");
    } else {
      const nextId = Math.max(...admins.value.map((x) => x.id)) + 1;
      admins.value.unshift({
        id: nextId,
        ...v,
        createdAt: "2026-01-28 13:00",
      });
      message.success("เพิ่มผู้ดูแลเรียบร้อย");
    }

    // TODO: call API
    formOpen.value = false;
  } finally {
    saving.value = false;
  }
}

function onToggleStatus(user: AdminUser, checked: boolean) {
  Modal.confirm({
    title: checked ? "ยืนยันการเปิดใช้งาน" : "ยืนยันการระงับ",
    content: checked
      ? `ต้องการเปิดใช้งาน ${user.name} ใช่ไหม?`
      : `ต้องการระงับ ${user.name} ใช่ไหม?`,
    okText: checked ? "เปิดใช้งาน" : "ระงับ",
    okType: checked ? "primary" : "danger",
    cancelText: "ยกเลิก",
    onOk: async () => {
      try {
        admins.value = await changeStatus(user.id);
        message.success("รีเฟรชข้อมูลเรียบร้อย");
      } catch {
        message.error("โหลดข้อมูลไม่สำเร็จ");
      } finally {
        loadAdmins();
      }
      message.success(checked ? "เปิดใช้งานแล้ว" : "ระงับแล้ว");
    },
  });
}


function reload() {
  loading.value = true;
  try {
    loadAdmins();
  } finally {
    loading.value = false;
  }
}

function openView(a: AdminUser) {
  dataPreview.value = a 
  previewOpen.value = true
}

// watch(keyword, (newVal, oldVal) => {
//   console.log("keyword เปลี่ยนจาก", oldVal, "เป็น", newVal);
// });

async function loadAdmins() {
  loading.value = true;
  try {
    admins.value = await getAdmins();
    message.success("รีเฟรชข้อมูลเรียบร้อย");
  } catch {
    message.error("โหลดข้อมูลไม่สำเร็จ");
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  loadAdmins();
});

</script>

<style scoped>
  .btn-preview {
    color: #595959;
    border-color: #d9d9d9;
    background-color: #ffffff;
  }

  .btn-preview:hover {
    color: #1677ff;
    border-color: #1677ff;
    background-color: rgba(22, 119, 255, 0.06);
  }

  /* แก้ไข (Edit) */
  .btn-edit {
    color: #1677ff;
    border-color: #1677ff;
    background-color: #ffffff;
  }

  .btn-edit:hover {
    color: #4096ff;
    border-color: #4096ff;
    background-color: rgba(22, 119, 255, 0.1);
  }

  .btn-preview-permission {
    color: #1677ff;
    border-color: #91caff;
    background-color: rgba(22, 119, 255, 0.04);
  }

  .btn-preview-permission:hover {
    color: #0958d9;
    border-color: #1677ff;
    background-color: rgba(22, 119, 255, 0.12);
  }
</style>
