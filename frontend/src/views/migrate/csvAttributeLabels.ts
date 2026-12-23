// Keys are the snake_case attribute names the CSV migration API uses.
export const CSV_ATTRIBUTE_LABEL_KEYS: Record<string, string> = {
	title: 'ticket.attributes.title',
	description: 'ticket.attributes.description',
	due_date: 'ticket.attributes.dueDate',
	start_date: 'ticket.attributes.startDate',
	end_date: 'ticket.attributes.endDate',
	done: 'ticket.attributes.done',
	priority: 'ticket.attributes.priority',
	labels: 'ticket.attributes.labels',
	reminder: 'ticket.attributes.reminders',
	project: 'ticket.attributes.project',
	ignore: 'migrate.csv.ignore',
}
