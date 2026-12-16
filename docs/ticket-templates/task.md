# Template: Task (label `task`)

Dùng cho một PR, khoảng 1-2 ngày công, kiểm thử được độc lập. Chỉ làm đúng Scope và AC, không thêm gì.

Tiêu đề: `<Động từ nguyên thể> <việc cần làm>`, ví dụ `Add the approval chain endpoint`.
Labels: `task`, một label priority (`P0|P1|P2`), `specified`.
Milestone: `<tên milestone>`.
Sub-issue của: `#<n Feature>` (hoặc `#<n Epic>` nếu đã đủ nhỏ để làm một PR).
Blocked by: các issue phụ thuộc (relationship của GitHub).

---

## Mô tả

<Một đoạn: thay đổi gì cho người dùng hoặc hệ thống, và vì sao bây giờ. Viết đoạn văn, không dùng checklist — GitHub đếm checklist trong body vào tracking sub-task.>

## Scope
- <Layer hoặc khu vực>: <việc cần làm, mức hành vi>. Contract: <route `/api/v2` hoặc file trong `frontend/src/client/`, nếu API đổi>. Xem `.agents/docs/api.md`.
- <Layer hoặc khu vực>: <việc cần làm>.

## Out of scope
- <Việc hấp dẫn nhưng ticket này không được làm, kèm số issue làm việc đó>

## Acceptance criteria

**AC-1** <Input hoặc trạng thái → kết quả mong đợi: status code, response, dữ liệu được ghi, màn hình hiển thị.>
**AC-2** <Như trên, cho hành vi tiếp theo.>

Đường lỗi:
**AC-3** <Input sai → báo lỗi, và những gì không được lưu.>
**AC-4** <Người gọi không có quyền hoặc ngoài phạm vi được chia sẻ → bị từ chối, không lộ dữ liệu.>
**AC-5** <Không được xảy ra: không ghi dòng, không gửi email, không lộ trường nhạy cảm trong log hoặc response.>

## Done when
- Có test tự động cho mọi AC, và PR liệt kê tên test đó. AC thủ công được đánh dấu `(manual)` kèm việc reviewer phải kiểm tra.
- Chuỗi UI mới có bản dịch đủ (nếu project đang dùng i18n).
- Có test chạy qua `mage test:feature` hoặc `mage test:web` (backend), `pnpm test:unit` (frontend), hoặc `mage test:e2e` khi chạm luồng người dùng.
- CI xanh và PR có `Closes #<n>`.

Ước lượng: <ngày>
Priority: <P0|P1|P2>
Depends on: #<n>, #<n>
Milestone: <tên>
