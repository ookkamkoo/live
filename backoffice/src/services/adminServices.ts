import { http } from "@/services/http";

export type AdminRole = "owner" | "admin" | "moderator";
export type AdminStatus = "active" | "suspended";

export type AdminUserDTO = {
  id: number;
  username: string;
  email: string;
  role: AdminRole;
  status: AdminStatus;
};

/** 🔹 ดึงผู้ดูแลทั้งหมด */
export async function getAdmins(): Promise<AdminUserDTO[]> {
  const res = await http.get("/api/v1/admins");
  const json = res.data;
  return json.data ?? json;
}

export async function changeStatus(id:number): Promise<AdminUserDTO[]> {
  const res = await http.get(`/api/v1/admins/status/${id}`);
  const json = res.data;
  return json.data ?? json;
}

/** 🔹 ดึงผู้ดูแลตาม ID */
export async function getAdminById(id: number): Promise<AdminUserDTO> {
  const res = await http.get(`/api/v1/admins/${id}`);
  const json = res.data;
  return json.data ?? json;
}
