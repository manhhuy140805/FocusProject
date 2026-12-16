# Template: Bug (label `bug`)

Dùng cho lỗi ở hành vi đã phát hành: trước đây chạy đúng, hoặc đã được đặc tả là đúng, nhưng giờ thì không. Hành vi mới hoặc còn thiếu là Task. Bug có thêm ba mục dưới đây trước Scope.

Tiêu đề: `Fix <điều sai, bằng lời người dùng>`, ví dụ `Fix timesheet total ignoring half days`.
Labels: `bug`, một label priority.
Milestone: `<tên milestone>`.
Sub-issue của: `#<n Feature>` hoặc `#<n Epic>` nếu có.

---

## Mô tả

<Một đoạn: người dùng thấy gì sai, ở đâu, ai bị ảnh hưởng.>

## Steps to reproduce
1. <Môi trường, vai trò và trạng thái dữ liệu>
2. <Thao tác>
3. <Thao tác>

## Actual result
<Điều xảy ra. Trích nguyên văn thông báo lỗi hoặc status code. Không dán dữ liệu cá nhân thật hay trường nhạy cảm.>

## Expected result
<Điều nên xảy ra, và issue, mục PRD hoặc AC nào nói như vậy.>

## Scope
- <Chỗ sửa: module hoặc màn hình, và nguyên nhân gốc nếu đã biết>

## Out of scope
- <Lỗi liên quan hoặc việc dọn dẹp, tạo issue riêng>

## Acceptance criteria

**AC-1** <Các bước reproduce giờ cho kết quả mong đợi.>
**AC-2** <Hành vi lân cận phải còn hoạt động (chặn hồi quy).>
**AC-3** <Trường hợp biên của cùng nguyên nhân: vai trò khác, phạm vi chia sẻ khác, ngôn ngữ khác, dữ liệu rỗng hoặc rất lớn.>

## Done when
- Có test hồi quy: fail khi chưa sửa, pass sau khi sửa, và PR ghi tên test đó.
- Mọi AC khác có test tự động, hoặc được đánh dấu `(manual)`.
- CI xanh và PR có `Closes #<n>`.

Priority: <P0|P1|P2>
Found in: <phiên bản, commit hoặc PR>
Depends on: #<n>, #<n>
