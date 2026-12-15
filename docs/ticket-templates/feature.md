# Template: Feature (label `feature`)

Dùng cho một tính năng người dùng thấy được, cần nhiều PR. Tách thành Task ngay trước khi bắt đầu làm, không tách sớm hơn. Agent không nhận Feature, chỉ nhận các Task con.

Tiêu đề: `<Danh từ cụm mô tả tính năng>`, ví dụ `Leave approval chain`.
Labels: `feature`, một label priority.
Milestone: `<tên milestone>`.
Sub-issue của: `#<n Epic>`.

---

<Một đoạn: tính năng là gì, ai dùng, vì sao. Ghi tên mục PRD nếu có.>

## Scope
- <Hành vi người dùng thấy được, nằm trong phạm vi>
- <Hành vi người dùng thấy được, nằm trong phạm vi>

## Out of scope
- <Hành vi để lại cho Feature hoặc Phase sau, kèm số issue nếu có>

## Acceptance criteria
Hành vi đầu cuối khi mọi Task con đã merge. Không lặp lại AC của Task.

**AC-1** <Người dùng, trạng thái và thao tác → kết quả quan sát được trên toàn luồng.>
**AC-2** <Đường lỗi: input sai hoặc thiếu quyền → bị từ chối, và những gì không được ghi.>

## Done when
- Mọi Task con đã đóng.
- <Kiểm tra thủ công, nếu có: ai kiểm tra gì, trên môi trường nào.>

Priority: <P0|P1|P2>
Depends on: #<n>, #<n>
Milestone: <tên>
