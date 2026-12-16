# Ví dụ: Task đã điền theo mẫu `task.md`

Đây là một ticket hoàn chỉnh theo mẫu, để nhìn cách render trên GitHub Issues.
Đừng copy ví dụ này làm ticket thật — copy từ `../task.md`.

Tiêu đề: `Append new tasks at the bottom of kanban views`
Labels: `task`, `P1`, `specified`.
Milestone: `MVP`.
Sub-issue của: `#<n Feature>`.
Blocked by: —

---

## Mô tả

Bucket kanban tích tụ theo thứ tự mới-nhất-trước vì mỗi task mới được đặt trên đầu view (position nhỏ hơn task thấp nhất). Người dùng luôn thấy ticket mới nhất đầu tiên và phải cuộn mới tìm được ticket cũ. Đặt batch task mới sau position cao nhất của view để ticket cũ nhất luôn đứng đầu, cuộn xuống mới gặp ticket mới hơn — khớp với chiều pagination cuộn để tải thêm.

## Scope
- `pkg/models/task_position.go`: `calculateNewPositionsForTasks` đặt batch task mới (không có position sẵn) sau position cao nhất của view, giữ thứ tự payload. Contract: không đổi API, không đổi schema.

## Out of scope
- Sắp lại position đã lưu của các bucket hiện có (thuộc dữ liệu người dùng, làm ticket riêng nếu cần).

## Acceptance criteria

**AC-1** Tạo task không có position trong một kanban view → position của task mới lớn hơn mọi task hiện có trong view, thứ tự payload giữa các task trong batch được giữ nguyên.
**AC-2** Tạo task trong saved-filter view → task mới vẫn được đặt trên đầu view (hành vi cũ giữ nguyên cho saved filter).

Đường lỗi:
**AC-3** View rỗng (chưa có position nào) → dùng vị trí mặc định theo index, không ghi position `0`.

## Done when
- Có test tự động cho mọi AC, và PR liệt kê tên test đó: `TestCalculateNewPositionsForTasksAppendsAtBottom`.
- CI xanh và PR có `Closes #<n>`.

Ước lượng: 1 ngày
Priority: P1
Depends on: —
Milestone: MVP
