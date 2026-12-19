// Kiểm contract PST; không thay bằng chứng HTTP, transaction PostgreSQL hoặc browser.
import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const spec = JSON.parse(readFileSync(new URL('../docs/api/project-setup.openapi.json', import.meta.url)))
const schemas = spec.components.schemas
const operations = Object.entries(spec.paths).flatMap(([path, methods]) => Object.entries(methods).map(([method, operation]) => ({ path, method, operation })))
const expected = [
  'GET /api/projects', 'POST /api/projects', 'GET /api/projects/{id}', 'PATCH /api/projects/{id}',
  'GET /api/project-manager-candidates', 'GET /api/projects/{id}/technical-lead-candidates',
  'GET /api/projects/{id}/task-groups', 'POST /api/projects/{id}/task-groups', 'PATCH /api/task-groups/{id}',
  'GET /api/projects/{id}/tasks', 'POST /api/projects/{id}/tasks', 'GET /api/tasks/{id}', 'PATCH /api/tasks/{id}',
]

test('PST giữ đúng13 method/path đã nối và operationId duy nhất', () => {
  assert.deepEqual(operations.map(({ path, method }) => `${method.toUpperCase()} ${path}`).sort(), expected.sort())
  assert.equal(new Set(operations.map(({ operation }) => operation.operationId)).size, 13)
  for (const { operation } of operations) assert.equal(operation['x-implementation-status'], 'implemented')
})

test('phiên thường, mutation cookie AND CSRF/Origin và body64KiB; mọi response no-store', () => {
  for (const { method, operation } of operations) {
    if (method === 'get') {
      assert.deepEqual(operation.security, [{ cookieAuth: [] }])
      assert.equal(operation.requestBody, undefined)
    } else {
      assert.deepEqual(operation.security, [{ cookieAuth: [], csrfHeader: [] }])
      assert.ok(operation.parameters.some(p => p.$ref === '#/components/parameters/Origin'))
      assert.equal(operation['x-body-limit-bytes'], 65536)
    }
    for (const response of Object.values(operation.responses)) {
      assert.equal(response.headers['Cache-Control'].schema.const, 'no-store')
      assert.equal(response.headers['Set-Cookie'], undefined)
    }
  }
})

test('snapshot đầy đủ và mandatory tường minh; PATCH không nhận actor/status/date', () => {
  for (const name of ['TechnicalLeadPatch', 'GroupPatch', 'TaskPatch']) {
    assert.equal(schemas[name].additionalProperties, false)
    assert.deepEqual(schemas[name].required, ['expected_before_values', 'changes'])
  }
  assert.deepEqual(schemas.GroupValues.required, ['group_name', 'description'])
  assert.deepEqual(schemas.TaskSpecBefore.required, schemas.TaskSpecChanges.required)
  assert.equal(schemas.TaskSpecBefore.additionalProperties, false)
  assert.equal(schemas.TaskSpecChanges.additionalProperties, false)
  for (const name of ['TaskSpecBefore', 'TaskSpecChanges']) {
    for (const forbidden of ['task_code', 'actor_id', 'status', 'current_assignee_id', 'planned_start_date', 'planned_end_date', 'first_assigned_at', 'project_id']) {
      assert.equal(schemas[name].properties[forbidden], undefined)
    }
    assert.equal(schemas[name].properties.requirements.maxItems, 50)
  }
  const requirement = schemas.RequirementInput
  assert.equal(requirement.additionalProperties, false)
  assert.ok(requirement.required.includes('is_mandatory'))
  assert.equal(requirement.properties.is_mandatory.type, 'boolean')
  assert.equal(requirement.properties.weight.type, 'integer')
  assert.equal(requirement.properties.weight.minimum, 1)
  assert.equal(requirement.properties.weight.maximum, 5)
  assert.equal(schemas.EstimateInput.type, 'string')
  assert.equal(schemas.EstimateValue.type, 'string')
})

test('projection list/picker đúng mục đích và error giữ request_id hiện hữu', () => {
  for (const field of ['description', 'note', 'original_start_date', 'original_end_date']) {
    assert.equal(schemas.ProjectSummary.properties[field], undefined)
    assert.ok(schemas.ProjectInfo.required.includes(field))
  }
  assert.deepEqual(Object.keys(schemas.Candidate.properties).sort(), ['employee_id', 'employee_code', 'fullname', 'position_name', 'department_name', 'job_level_name'].sort())
  assert.deepEqual(Object.keys(schemas.ProjectPermissions.properties).sort(), ['appoint_technical_lead', 'read_structure', 'edit_structure'].sort())
  assert.equal(schemas.Error.additionalProperties, false)
  assert.equal(schemas.Error.properties.request_id.type, 'string')
  assert.ok(schemas.Error.properties.code.enum.includes('COMMIT_OUTCOME_UNKNOWN'))
  assert.ok(schemas.Error.properties.code.enum.includes('SPEC_FROZEN'))
})
