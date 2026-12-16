# Ticket templates

Ticket FocusProject nằm trên GitHub Issues (`manhhuy140805/FocusProject`). Không dùng field "type" như OpenProject: loại ticket là **label**, còn cấp cha, thứ tự và trạng thái dùng cơ chế sẵn có của GitHub.

Cách dùng: copy phần dưới dòng `---` của file tương ứng vào body issue mới, thay mọi `<placeholder>`, xoá dòng không áp dụng. Xem ví dụ đã điền đầy đủ trong [`examples/`](./examples/).

| File | Label loại (phải tạo trước) | Khác |
| --- | --- | --- |
| `epic.md` | `epic` | Không có AC |
| `feature.md` | `feature` | Có AC end-to-end |
| `task.md` | `task` | Một PR, có AC |
| `bug.md` | `bug` (label có sẵn) | Có steps to reproduce |
| `milestone.md` | **Milestone** | Có exit conditions |
| `qa-clarification.md` | Không có label: comment trên issue | Tiếng Việt |
| `vikunja-description.html` | — | Mẫu HTML cho phần Description trên app (Vikunja lưu HTML, dán markdown sẽ hiện chữ thô) |

Ví dụ điền mẫu: [`examples/task-example.md`](./examples/task-example.md).

## Quy tắc chung

- **Một label loại** cho mỗi issue: `epic`, `feature`, `task` hoặc `bug`. Không gắn hai loại cùng lúc.
- **Priority**: label `P0`, `P1`, `P2`. Mỗi issue có đúng một label priority.
- **Triage**: gắn nhãn `specified` khi ticket đã được duyệt spec và sẵn sàng bắt đầu làm.
- **Phiên bản / đợt phát hành**: GitHub Milestone (ví dụ `MVP`, `Phase 2`). Không dùng label cho việc này.
- **Cấp cha**: dùng GitHub sub-issues (Feature là cha của Task, Epic là cha của Feature).
- **Phụ thuộc**: dùng relationship "blocked by" của GitHub, đồng thời ghi `Depends on: #<n>, #<n>` trong body.
- **Tiêu đề**: bắt đầu bằng động từ nguyên thể, nói rõ việc cần làm. Không có mã khu vực kiểu `LV-3`. Số issue của GitHub là mã định danh.
- **Không dùng checklist `- [ ]` trong body**: GitHub đếm mọi mục checklist trong body vào phần tracking sub-task của issue. Chỉ sub-issue thật (ticket) mới tính là subtask; AC và `Done when` viết dạng `**AC-n**` / gạch đầu dòng như mẫu.
- **Task tách từ Feature**: ghi `Part of #<feature>` trong body, dùng sub-issue thay cho đánh số `3a`, `3b`.
- **PR**: body có `Closes #<n>` và liệt kê AC nào có test.

Nhãn cần tạo trên repo nếu chưa có: `epic`, `feature`, `task`, `P0`, `P1`, `P2`, `specified`. Nhãn `bug` đã có sẵn.
