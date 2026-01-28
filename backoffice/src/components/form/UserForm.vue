<template>
  <a-form layout="vertical">
    <a-form-item label="Name" :required="true">
      <a-input
        v-model:value="local.name"
        placeholder="เช่น Admin One"
        @input="emitChange"
      />
    </a-form-item>

    <a-form-item label="Username" :required="true">
      <a-input
        v-model:value="local.username"
        placeholder="เช่น admin01"
        @input="emitChange"
      />
    </a-form-item>

    <a-form-item :label="passwordLabel" :required="isCreate">
      <a-input-password
        v-model:value="local.password"
        :placeholder="isCreate ? 'ตั้งรหัสผ่าน' : 'เว้นว่างถ้าไม่เปลี่ยน'"
        allow-clear
        @input="emitChange"
      />
    </a-form-item>

    <a-form-item label="Role" :required="true">
      <a-select v-model:value="local.role" @change="emitChange">
        <a-select-option value="owner">Owner</a-select-option>
        <a-select-option value="admin">Admin</a-select-option>
        <a-select-option value="moderator">Moderator</a-select-option>
      </a-select>
    </a-form-item>

    <a-form-item label="Status" :required="true">
      <a-select v-model:value="local.status" @change="emitChange">
        <a-select-option value="active">Active</a-select-option>
        <a-select-option value="suspended">Suspended</a-select-option>
      </a-select>
    </a-form-item>
  </a-form>
</template>

<script setup lang="ts">
import { computed, reactive, watch } from "vue";

type AdminRole = "owner" | "admin" | "moderator";
type AdminStatus = "active" | "suspended";

export type AdminFormValue = {
  name: string;
  username: string;
  password: string; // create: ต้องกรอก, edit: อาจเว้นว่างได้
  role: AdminRole;
  status: AdminStatus;
};

const props = defineProps<{
  modelValue: AdminFormValue;
  mode?: "create" | "edit";
}>();

const emit = defineEmits<{
  (e: "update:modelValue", v: AdminFormValue): void;
}>();

const isCreate = computed(() => (props.mode ?? "create") === "create");
const passwordLabel = computed(() => (isCreate.value ? "Password" : "Password (optional)"));

const local = reactive<AdminFormValue>({
  name: "",
  username: "",
  password: "",
  role: "admin",
  status: "active",
});

watch(
  () => props.modelValue,
  (v) => Object.assign(local, v),
  { deep: true, immediate: true }
);

function emitChange() {
  emit("update:modelValue", { ...local });
}
</script>
