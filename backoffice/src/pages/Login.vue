<template>
  <div class="page">
    <div class="bg-orb orb-1"></div>
    <div class="bg-orb orb-2"></div>
    <div class="container">
      <a-card class="card" :bordered="false">
        <div class="card-head">
          <div class="mini-logo">BO</div>
          <div class="head-text">
            <div class="head-title">เข้าสู่ระบบผู้ดูแล</div>
            <div class="head-sub">กรอกข้อมูลเพื่อเข้าหน้าจัดการระบบ</div>
          </div>
        </div>

        <a-alert
          v-if="err"
          type="error"
          show-icon
          :message="err"
          style="margin-bottom: 14px"
        />

        <a-form layout="vertical" @submit.prevent="onSubmit">
          <a-form-item
            label="Username"
            :validateStatus="uErr ? 'error' : ''"
            :help="uErr"
          >
            <a-input
              v-model:value="username"
              size="large"
              placeholder="username"
              autocomplete="username"
              @keyup.enter="onSubmit"
            >
              <template #prefix>
                <UserOutlined />
              </template>
            </a-input>
          </a-form-item>

          <a-form-item
            label="Password"
            :validateStatus="pErr ? 'error' : ''"
            :help="pErr"
          >
            <a-input-password
              v-model:value="password"
              size="large"
              placeholder="••••••••"
              autocomplete="current-password"
              @keyup.enter="onSubmit"
            >
              <template #prefix>
                <LockOutlined />
              </template>
            </a-input-password>
          </a-form-item>

          <div class="row">
              <a-checkbox v-model:checked="remember">Remember me</a-checkbox>
          </div>

          <a-button
            type="primary"
            size="large"
            block
            :loading="loading"
            @click="onSubmit"
          >
            Login
          </a-button>

          <div class="hint center">
            By continuing, you agree to the internal access policy.
          </div>
        </a-form>
      </a-card>
    </div>

    <div class="footer">© {{ new Date().getFullYear() }} Backoffice</div>
  </div>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { message } from "ant-design-vue";
import { UserOutlined, LockOutlined } from "@ant-design/icons-vue";
import { useAuthStore } from "../stores/auth";
import { login, getErrorMessage } from "../services/authService";

const router = useRouter();
const auth = useAuthStore();

const username = ref("superAdmin");
const password = ref("1234");
const remember = ref(true);
const loading = ref(false);

const err = ref("");
const uErr = ref("");
const pErr = ref("");

function validate() {
  uErr.value = username.value.trim() ? "" : "กรอก username";
  pErr.value = password.value ? "" : "กรอก password";
  return !uErr.value && !pErr.value;
}

// function forgot() {
//   message.info("ติดต่อแอดมินระบบเพื่อรีเซ็ตรหัสผ่าน");
// }

async function onSubmit() {
  err.value = "";
  if (!validate()) return;

  loading.value = true;
  try {
    const data = await login({
      username: username.value,
      password: password.value,
      remember: remember.value,
    });

    auth.setSession({ token: data.token, user: data.user });

    message.success("เข้าสู่ระบบสำเร็จ");
    router.push("/dashboard");
  } catch (e: unknown) {
    err.value = getErrorMessage(e);
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped>
.page{
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background:
    radial-gradient(1200px 600px at 20% 10%, rgba(24,144,255,.18), transparent 55%),
    radial-gradient(1000px 700px at 90% 30%, rgba(82,196,26,.12), transparent 55%),
    linear-gradient(180deg, #0b1220 0%, #0b1220 35%, #0f172a 100%);
  position: relative;
  overflow: hidden;
}

.bg-orb{
  position:absolute;
  border-radius: 999px;
  filter: blur(55px);
  opacity: .55;
  pointer-events:none;
}
.orb-1{ width: 420px; height: 420px; left: -120px; top: -120px; background: rgba(24,144,255,.55); }
.orb-2{ width: 520px; height: 520px; right: -180px; bottom: -180px; background: rgba(82,196,26,.35); }

.center{
  text-align: center;
}
.container{
  flex: 1;
  display: flex;
  grid-template-columns: 1.1fr 1fr;
  gap: 22px;
  align-items: center;
  max-width: 980px;
  margin: 0 auto;
  padding: 28px 18px;
}

.brand{
  display: block;
}
.brand-card{
  color: #e5e7eb;
  padding: 22px;
  border-radius: 18px;
  border: 1px solid rgba(255,255,255,.10);
  background: rgba(255,255,255,.06);
  backdrop-filter: blur(10px);
  box-shadow: 0 12px 40px rgba(0,0,0,.35);
}
.brand-logo{
  width: 52px;
  height: 52px;
  border-radius: 14px;
  display:flex;
  align-items:center;
  justify-content:center;
  font-weight: 800;
  letter-spacing: .5px;
  color: #fff;
  background: linear-gradient(135deg, rgba(24,144,255,.95), rgba(82,196,26,.85));
  margin-bottom: 14px;
}
.brand-title{
  font-size: 32px;
  font-weight: 800;
  margin-bottom: 8px;
}
.brand-sub{
  color: rgba(229,231,235,.78);
  line-height: 1.6;
  margin-bottom: 16px;
}
.brand-pills{ display:flex; gap: 8px; flex-wrap: wrap; }
.pill{
  font-size: 12px;
  padding: 6px 10px;
  border-radius: 999px;
  border: 1px solid rgba(255,255,255,.14);
  background: rgba(255,255,255,.06);
}

.card{
  width: 420px;
  justify-self: end;
  border-radius: 18px;
  overflow: hidden;
  box-shadow: 0 14px 44px rgba(0,0,0,.45);
}

.card :deep(.ant-card-body){
  padding: 22px;
}

.card-head{
  display:flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 12px;
}
.mini-logo{
  width: 44px;
  height: 44px;
  border-radius: 14px;
  display:flex;
  align-items:center;
  justify-content:center;
  font-weight: 900;
  color: #fff;
  background: linear-gradient(135deg, #1677ff, #52c41a);
}
.head-title{
  font-size: 18px;
  font-weight: 800;
  color: rgba(0,0,0,.88);
}
.head-sub{
  font-size: 13px;
  color: rgba(0,0,0,.50);
  margin-top: 2px;
}

.row{
  display:flex;
  justify-content: space-between;
  align-items: center;
  margin: 6px 0 14px;
}
.link{
  font-size: 13px;
  color: #1677ff;
  cursor: pointer;
}
.hint{
  margin-top: 12px;
  font-size: 12px;
  color: rgba(0,0,0,.45);
}

.footer{
  text-align: center;
  padding: 14px 0 20px;
  color: rgba(229,231,235,.6);
  font-size: 12px;
}

@media (max-width: 900px){
  .container{
    grid-template-columns: 1fr;
    justify-items: center;
  }
  .brand{ display:none; }
  .card{ justify-self: center; width: min(576px, 100%); }
}

@media (max-width: 576px){
  .container,.card{
    width: 100%;
  }
}
</style>
