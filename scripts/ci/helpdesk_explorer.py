"""Compare the real documentation requests with the Helpdesk database fixtures."""
import hashlib
import json


COLLECTION = '/api/labels/'
NOT_FOUND = {'code': 'not_found', 'errors': []}


def validate_document(result, source):
    document = json.loads(source)
    operations = [operation['operationId'] for path in document['paths'].values()
                  for operation in path.values() if isinstance(operation, dict) and 'operationId' in operation]
    if (document['openapi'] != '3.1.1' or document['info']['title'] != 'Helpdesk API'
            or result.get('schema_sha256') != hashlib.sha256(source).hexdigest()
            or type(result.get('operations')) is not int or result['operations'] != len(operations)
            or len(operations) != len(set(operations))):
        raise ValueError('the Helpdesk explorer and the installed client used different documents')


def request(via, method, path, status, body, csrf=False):
    return dict(via=via, method=method, path=path, status=status, csrf=csrf, body=body)


def compare_requests(result, expected):
    # JSON comparison also distinguishes boolean and integer values.
    if json.dumps(result.get('requests'), sort_keys=True) != json.dumps(expected, sort_keys=True):
        raise ValueError('Helpdesk explorer HTTP events differ from the scoped native rows or admission policy')


def verify_read(result, source, native, reference):
    validate_document(result, source)
    if result.get('guest') != [{'path': path, 'status': 403, 'code': 'not_authenticated'}
                               for path in ('/docs/api/', '/api/openapi.json')]:
        raise ValueError('anonymous Helpdesk HTML and JSON admission differ')
    scope = result['scope']
    selected, outside = scope['selected'], scope['outside']
    labels = {r['id']: {k: r[k] for k in ('id', 'name', 'category')} for r in native['committed_labels']}
    if (type(selected) is not int or type(outside) is not int or selected not in labels or outside not in labels
            or labels[selected]['category'] == labels[outside]['category']
            or labels[outside]['name'] != 'Private outside label' or native['label_usage_read_only_unchanged'] is not True):
        raise ValueError('the native fixture did not retain both selected and outside labels')
    visible = sorted((r for r in labels.values() if r['category'] == labels[selected]['category']), key=lambda r: r['id'])
    inside_path, outside_path = (f'{COLLECTION}{pk}/' for pk in (selected, outside))
    expected = [request('explorer', 'GET', COLLECTION+'?limit=100', reference['list'],
                        {'items': visible, 'limit': 100, 'offset': 0, 'count': len(visible)})]
    expected += [request('explorer', 'GET', inside_path, reference['selected_html'], labels[selected]),
                 request('api', 'GET', inside_path, reference['selected_get'], labels[selected]),
                 request('explorer', 'GET', outside_path, reference['outside_html'], NOT_FOUND),
                 request('api', 'GET', outside_path, reference['outside_get'], NOT_FOUND)]
    expected += [request(via, 'PATCH', outside_path, reference['outside_patch'], NOT_FOUND, csrf=True) for via in ('explorer', 'api')]
    expected.append(request('api', 'PATCH', inside_path, reference['missing_csrf'], {'code': 'csrf_rejected', 'errors': []}))
    compare_requests(result, expected)


def verify_writes(result, source, native, sdk, reference):
    validate_document(result, source)
    created = result['created_id']
    labels = native['labels']
    if (type(created) is not int or not 0 < created < 1 << 63
            or created in (int(sdk['deleted_id']), int(sdk['retained_id']))
            or any(row['id'] == created for row in labels)):
        raise ValueError('the documentation form must create and remove its own label')
    retained = next((r for r in labels if r['id'] == int(sdk['retained_id'])), None)
    if retained is None:
        raise ValueError('the native database lost the installed client label')
    actual = {'id': created, 'name': 'Explorer label', 'category': retained['category']}
    renamed = actual | {'name': 'Explorer renamed'}
    path = f'{COLLECTION}{created}/'
    compare_requests(result, [
        request('explorer', 'POST', COLLECTION, 201, actual, csrf=True),
        request('explorer', 'PATCH', path, reference['selected_patch'], renamed, csrf=True),
        request('api', 'GET', path, 200, renamed),
        request('explorer', 'DELETE', path, 204, None, csrf=True),
        request('api', 'GET', path, 404, NOT_FOUND),
    ])
