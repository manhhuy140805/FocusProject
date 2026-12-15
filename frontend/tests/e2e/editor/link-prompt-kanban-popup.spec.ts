import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {BucketFactory} from '../../factories/bucket'
import {TaskFactory} from '../../factories/task'
import {TaskBucketFactory} from '../../factories/task_buckets'

// Regression coverage for #2940: the link prompt used to be painted behind and
// unfocusable through the focus trap of the native <dialog> that rendered the
// Kanban task popup, making "set link" a no-op. The task detail now opens as a
// dedicated page without a dialog, but the flow from a Kanban card into the
// description editor must still work.
test.describe('Editor link prompt in the task page opened from Kanban', () => {
	test('creates a link in the description', async ({authenticatedPage: page}) => {
		const projects = await ProjectFactory.create(1)
		const views = await ProjectViewFactory.create(1, {
			id: 1,
			project_id: projects[0].id,
			view_kind: 3,
			bucket_configuration_mode: 1,
		})
		const buckets = await BucketFactory.create(1, {
			project_view_id: views[0].id,
		})
		const tasks = await TaskFactory.create(1, {
			project_id: projects[0].id,
			description: 'link me',
			index: 1,
		})
		await TaskBucketFactory.create(1, {
			task_id: tasks[0].id,
			bucket_id: buckets[0].id,
			project_view_id: views[0].id,
		})

		// A wide viewport keeps the editor toolbar from overflowing at the
		// default 1280px width, where the right panel leaves too little
		// room and the Link button moves into the overflow menu.
		await page.setViewportSize({width: 1920, height: 1080})
		await page.goto(`/projects/${projects[0].id}/${views[0].id}`)

		const card = page.locator('.kanban .bucket .tasks .task').filter({hasText: tasks[0].title})
		await expect(card).toBeVisible()
		await card.click()
		await expect(page).toHaveURL(new RegExp(`/tasks/${tasks[0].id}`))

		const description = page.locator('.details.content.description')
		const editButton = description.locator('.tiptap button.done-edit').filter({hasText: 'Edit'})
		await expect(editButton).toBeVisible({timeout: 10000})
		await editButton.click()

		const editor = description.locator('[contenteditable="true"]').first()
		await expect(editor).toBeVisible({timeout: 10000})
		await editor.click()
		await page.keyboard.press('ControlOrMeta+a')

		await description.locator('.editor-toolbar__button').filter({hasText: 'Link'}).click()

		const urlInput = page.locator('input.input[placeholder="URL"]')
		await expect(urlInput).toBeVisible()
		await urlInput.fill('https://vikunja.io')
		await urlInput.press('Enter')

		const link = editor.locator('a[href="https://vikunja.io"]')
		await expect(link).toBeVisible()
		await expect(link).toHaveText('link me')
	})

	test('Escape cancels the link prompt and stays on the task page', async ({authenticatedPage: page}) => {
		const projects = await ProjectFactory.create(1)
		const views = await ProjectViewFactory.create(1, {
			id: 1,
			project_id: projects[0].id,
			view_kind: 3,
			bucket_configuration_mode: 1,
		})
		const buckets = await BucketFactory.create(1, {
			project_view_id: views[0].id,
		})
		const tasks = await TaskFactory.create(1, {
			project_id: projects[0].id,
			description: 'link me',
			index: 1,
		})
		await TaskBucketFactory.create(1, {
			task_id: tasks[0].id,
			bucket_id: buckets[0].id,
			project_view_id: views[0].id,
		})

		await page.goto(`/projects/${projects[0].id}/${views[0].id}`)

		const card = page.locator('.kanban .bucket .tasks .task').filter({hasText: tasks[0].title})
		await expect(card).toBeVisible()
		await card.click()
		await expect(page).toHaveURL(new RegExp(`/tasks/${tasks[0].id}`))

		const description = page.locator('.details.content.description')
		const editButton = description.locator('.tiptap button.done-edit').filter({hasText: 'Edit'})
		await expect(editButton).toBeVisible({timeout: 10000})
		await editButton.click()

		const editor = description.locator('[contenteditable="true"]').first()
		await expect(editor).toBeVisible({timeout: 10000})
		await editor.click()
		await page.keyboard.press('ControlOrMeta+a')

		await description.locator('.editor-toolbar__button').filter({hasText: 'Link'}).click()

		const urlInput = page.locator('input.input[placeholder="URL"]')
		await expect(urlInput).toBeVisible()
		await urlInput.press('Escape')

		// The prompt is gone, and the task page stays open.
		await expect(urlInput).toBeHidden()
		await expect(page.locator('.task-view')).toBeVisible()
		await expect(page).toHaveURL(new RegExp(`/tasks/${tasks[0].id}`))
	})
})
