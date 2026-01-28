<template>
  <div>
    <a-page-header
      title="ผู้ใช้งาน"
      sub-title="จัดการข้อมูลผู้ใช้งานในระบบ"
    />

    <a-card>
      <a-table
        :columns="columns"
        :data-source="users"
        :loading="loading"
        row-key="id"
      >
        <template #bodyCell="{ column }">
          <template v-if="column.key === 'action'">
            <a-space>
              <a-button size="small" type="link">แก้ไข</a-button>
              <a-button size="small" type="link" danger>ลบ</a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";

type User = {
  id: number;
  username: string;
  name: string;
  status: string;
};

const loading = ref(false);

const users = ref<User[]>([
  {
    id: 1,
    username: "admin",
    name: "Administrator",
    status: "active",
  },
  {
    id: 2,
    username: "user01",
    name: "User One",
    status: "inactive",
  },
]);

const columns = [
  {
    title: "ID",
    dataIndex: "id",
    key: "id",
    width: 80,
  },
  {
    title: "Username",
    dataIndex: "username",
    key: "username",
  },
  {
    title: "ชื่อ",
    dataIndex: "name",
    key: "name",
  },
  {
    title: "สถานะ",
    dataIndex: "status",
    key: "status",
  },
  {
    title: "จัดการ",
    key: "action",
    width: 160,
  },
];

onMounted(() => {
  // TODO: เรียก API /users
});
</script>
