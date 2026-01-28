<template>
  <div>
    <a-page-header
      title="ตั้งค่าระบบ"
      sub-title="ปรับค่าพื้นฐานของระบบ Live Stream"
    />

    <a-card>
      <a-form
        layout="vertical"
        :model="form"
        @finish="onSave"
      >
        <a-row :gutter="[16, 16]">
          <a-col :xs="24" :md="12">
            <a-form-item label="API Base URL" name="apiBaseUrl">
              <a-input v-model:value="form.apiBaseUrl" placeholder="https://api.example.com" />
            </a-form-item>
          </a-col>

          <a-col :xs="24" :md="12">
            <a-form-item label="Stream Server URL" name="streamServerUrl">
              <a-input v-model:value="form.streamServerUrl" placeholder="wss://stream.example.com" />
            </a-form-item>
          </a-col>

          <a-col :xs="24" :md="12">
            <a-form-item label="Timeout (ms)" name="timeoutMs">
              <a-input-number v-model:value="form.timeoutMs" style="width: 100%" :min="1000" :max="120000" />
            </a-form-item>
          </a-col>

          <a-col :xs="24" :md="12">
            <a-form-item label="โหมดระบบ" name="mode">
              <a-select v-model:value="form.mode">
                <a-select-option value="production">Production</a-select-option>
                <a-select-option value="staging">Staging</a-select-option>
                <a-select-option value="development">Development</a-select-option>
              </a-select>
            </a-form-item>
          </a-col>

          <a-col :xs="24" :md="12">
            <a-form-item label="เปิดใช้งาน Maintenance" name="maintenance">
              <a-switch v-model:checked="form.maintenance" />
            </a-form-item>
          </a-col>

          <a-col :xs="24" :md="12">
            <a-form-item label="เก็บ log (วัน)" name="logRetentionDays">
              <a-input-number v-model:value="form.logRetentionDays" style="width: 100%" :min="1" :max="365" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-divider />

        <a-space>
          <a-button type="primary" html-type="submit" :loading="saving">
            บันทึก
          </a-button>
          <a-button @click="onReset" :disabled="saving">
            รีเซ็ต
          </a-button>
        </a-space>
      </a-form>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { message } from "ant-design-vue";

type SettingForm = {
  apiBaseUrl: string;
  streamServerUrl: string;
  timeoutMs: number;
  mode: "production" | "staging" | "development";
  maintenance: boolean;
  logRetentionDays: number;
};

const saving = ref(false);

const defaultForm: SettingForm = {
  apiBaseUrl: import.meta.env.VITE_API_BASE || "http://localhost:3000",
  streamServerUrl: "wss://localhost:7880",
  timeoutMs: 15000,
  mode: "development",
  maintenance: false,
  logRetentionDays: 30,
};

const form = reactive<SettingForm>({ ...defaultForm });

function onReset() {
  Object.assign(form, defaultForm);
  message.info("รีเซ็ตค่าเรียบร้อย");
}

async function onSave() {
  saving.value = true;
  try {
    // TODO: call API /api/v1/settings (save)
    // await http.post("/api/v1/settings", form)

    // demo: save to localStorage
    localStorage.setItem("system_settings", JSON.stringify(form));
    message.success("บันทึกการตั้งค่าเรียบร้อย");
  } finally {
    saving.value = false;
  }
}

onMounted(() => {
  // demo: load from localStorage
  const raw = localStorage.getItem("system_settings");
  if (raw) {
    try {
      Object.assign(form, JSON.parse(raw));
    } catch {
      // ignore
    }
  }
});
</script>
