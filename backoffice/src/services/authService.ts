import type { AxiosError } from "axios";
import { http } from "./http"; // ปรับ path ให้ตรงโปรเจกต์คุณ

export type LoginRequest = {
  username: string;
  password: string;
  remember?: boolean;
};

export type ApiSuccess<T> = {
  status: "success";
  message: string;
  data: T;
  time: string;
};

export type ApiError = {
  status: "error";
  message: string;
  error?: string;
  time: string;
};

export type LoginPayload = {
  token: string;
  user: any;
};

export function getErrorMessage(e: unknown): string {
  const err = e as AxiosError<ApiError>;
  return (
    err?.response?.data?.message ||
    err?.response?.data?.error ||
    err?.message ||
    "Login ไม่สำเร็จ"
  );
}

export async function login(req: LoginRequest): Promise<LoginPayload> {
  const { data } = await http.post<ApiSuccess<LoginPayload>>("/api/v1/auth/login", {
    username: req.username.trim(),
    password: req.password,
    remember: !!req.remember,
  });

  // ✅ token/user อยู่ใน data.data
  return data.data;
}
