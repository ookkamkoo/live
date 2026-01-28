<template>
  <a-layout style="height: 100%">
    <a-layout-sider
        v-model:collapsed="collapsed"
        :trigger="null"
        collapsible
        class="sider"
    >
    <div class="logo"><h2>Live Stream</h2></div>

        <!-- เมนูด้านบน -->
        <a-menu
        v-model:selectedKeys="selectedKeys"
        theme="dark"
        mode="inline"
        @click="onMenuClick"
        >
            <!-- Dashboard -->
            <a-menu-item key="/dashboard">
                <HomeOutlined />
                <span>แดชบอร์ด</span>
            </a-menu-item>
            <a-menu-item disabled class="menu-label-setting">
                MANAGE
            </a-menu-item>
            <!-- Live Operations -->
            <a-sub-menu key="live">
                <template #title>
                <span>
                    <VideoCameraOutlined />
                    <span>ควบคุมไลฟ์</span>
                </span>
                </template>

                <a-menu-item key="/live/rooms">
                <VideoCameraOutlined />
                <span>โต๊ะถ่ายทอดสด</span>
                </a-menu-item>

                <a-menu-item key="/live/dealers">
                <UserSwitchOutlined />
                <span>ดีลเลอร์</span>
                </a-menu-item>

                <!-- <a-menu-item key="/chat">
                <MessageOutlined />
                <span>แชทสด</span>
                </a-menu-item> -->
            </a-sub-menu>

            <!-- Game Control -->
            <a-sub-menu key="game">
                <template #title>
                <span>
                    <AppstoreOutlined />
                    <span>จัดการเกม</span>
                </span>
                </template>

                <a-menu-item key="/game/games">
                <TrophyOutlined />
                <span>เกม & โต๊ะ</span>
                </a-menu-item>

                <a-menu-item key="/game/rounds">
                <ClockCircleOutlined />
                <span>รอบเกม & ผล</span>
                </a-menu-item>

                <a-menu-item key="/game/bets">
                <DollarOutlined />
                <span>การเดิมพัน</span>
                </a-menu-item>
            </a-sub-menu>

            <!-- Player & Finance -->
            <a-sub-menu key="player">
                <template #title>
                <span>
                    <UserOutlined />
                    <span>ผู้เล่น</span>
                </span>
                </template>

                <a-menu-item key="/player/players">
                <TeamOutlined />
                <span>ผู้เล่น</span>
                </a-menu-item>
            </a-sub-menu>

            <a-menu-item disabled class="menu-label-setting">
                REPORT
            </a-menu-item>

            <!-- Player & Finance -->
            <a-sub-menu key="/reports">
                <template #title>
                <span>
                    <BarChartOutlined />
                    <span>รายงาน</span>
                </span>
                </template>

                <a-menu-item key="/player/players">
                <BarChartOutlined />
                <span>รายงาน</span>
                </a-menu-item>
            </a-sub-menu>


            <!-- History / Logs -->
            <a-menu-item key="/history">
                <HistoryOutlined />
                <span>ประวัติการใช้งาน</span>
            </a-menu-item>

            <a-menu-item disabled class="menu-label-setting">
                GENERAL
            </a-menu-item>

            <!-- System Settings -->
            <a-menu-item key="/users">
                <SettingOutlined />
                <span>ผู้ดูแล</span>
            </a-menu-item>

            <!-- System Settings -->
            <a-menu-item key="/settings">
                <SettingOutlined />
                <span>ตั้งค่าระบบ</span>
            </a-menu-item>
        </a-menu>


        <!-- ปุ่มออกจากระบบ (ติดล่างสุด) -->
        <div class="logout">
            <a-menu theme="dark" mode="inline">
            <a-menu-item key="logout" @click="onLogout">
                <LogoutOutlined />
                <span>ออกจากระบบ</span>
            </a-menu-item>
            </a-menu>
        </div>
    </a-layout-sider>

    <a-layout>
      <a-layout-header style="background: #fff; padding: 0 18px;" class="collapsed-active" :class="{ 'collapsed-active-toggle': collapsed }">
        <menu-unfold-outlined
          v-if="collapsed"
          class="trigger"
          @click="collapsed = !collapsed"
        />
        <menu-fold-outlined
          v-else
          class="trigger"
          @click="collapsed = !collapsed"
        />
      </a-layout-header>

      <a-layout-content
        :style="{
          margin: '24px 16px',
          padding: '24px',
          background: '#fff',
          minHeight: '280px',
        }"
        class="collapsed-active"
        :class="{ 'collapsed-active-toggle': collapsed }"
      >
        <router-view />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script lang="ts" setup>
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  HomeOutlined,
  VideoCameraOutlined,
  UserOutlined,
  HistoryOutlined,
  SettingOutlined,

  AppstoreOutlined,
  TrophyOutlined,
  ClockCircleOutlined,
  DollarOutlined,

  UserSwitchOutlined,
//   MessageOutlined,

  TeamOutlined,
//   WalletOutlined,
//   CreditCardOutlined,

  BarChartOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined
} from "@ant-design/icons-vue";

const router = useRouter();
const route = useRoute();

const collapsed = ref(false);
const selectedKeys = ref<string[]>([route.path]);

function onMenuClick(info: { key: string }) {
  selectedKeys.value = [info.key];
  router.push(info.key);
}

function onLogout() {
//   auth.logout();
//   router.push("/login");
}

// sync เมนูกับ url (กรณีเปลี่ยน route จากที่อื่น)
watch(
  () => route.path,
  (p) => (selectedKeys.value = [p])
);
</script>

<style scoped>
.trigger {
  font-size: 18px;
  line-height: 64px;
  padding: 0 24px;
  cursor: pointer;
  transition: color 0.3s;
}
.trigger:hover {
  color: #1890ff;
}

.logo {
  text-align: center;
  color: white;
  padding: 10px 0;
}

.sider {
  display: flex;
  flex-direction: column;
  height: 100vh;
  position: fixed;
}

.logout {
  border-top: 1px solid rgba(255, 255, 255, 0.15);
  position: absolute;
  bottom: 0;
  width: 100%;
}
.collapsed-active{
    padding-left: 200px !important;
    transition: padding-left 0.3s ease;
}
.collapsed-active-toggle{
    padding-left: 80px !important;
    transition: padding-left 0.3s ease;
}
.menu-label-setting{
  cursor: default;
  font-size: 11px;
  text-transform: uppercase;
  opacity: 0.6;
}
</style>