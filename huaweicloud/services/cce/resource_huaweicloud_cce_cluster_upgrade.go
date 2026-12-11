package cce

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/chnsz/golangsdk"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/config"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/utils"
)

// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}
// @API CCE POST /api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgradeworkflows
// @API CCE POST /api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgrade
// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgrade/tasks/{task_id}
// @API CCE POST /api/v3/projects/{project_id}/clusters/{cluster_id}/operation/precheck
// @API CCE GET /api/v3/projects/{project_id}/clusters/{cluster_id}/operation/precheck/tasks/{task_id}
// @API CCE POST /api/v3.1/projects/{project_id}/clusters/{cluster_id}/operation/snapshot
// @API CCE GET /api/v3.1/projects/{project_id}/clusters/{cluster_id}/operation/snapshot/tasks
// @API CCE POST /api/v3/projects/{project_id}/clusters/{cluster_id}/operation/postcheck
var clusterUpgradeNonUpdatableParams = []string{"cluster_id", "target_version", "current_version", "addons", "is_snapshot",
	"addons.*.addon_template_name",
	"addons.*.operation",
	"addons.*.version",
	"addons.*.values",
	"node_order", "nodepool_order",
	"strategy",
	"strategy.*.type",
	"strategy.*.in_place_rolling_update",
	"strategy.*.in_place_rolling_update.*.user_defined_step",
	"skipped_check_item_list",
	"skipped_check_item_list.*.name",
	"skipped_check_item_list.*.resource_selector",
	"skipped_check_item_list.*.resource_selector.*.key",
	"skipped_check_item_list.*.resource_selector.*.values",
	"skipped_check_item_list.*.resource_selector.*.operator",
	"is_only_upgrade",
	"is_postcheck",
}

const (
	workflowPhaseInit    = "Init"
	workflowPhaseQueuing = "Queuing"
	workflowPhaseRunning = "Running"
	workflowPhaseSuccess = "Success"
	workflowPhaseFailed  = "Failed"
	workflowPhasePending = "Pending"

	upgradePointPreCheck  = "PreCheck"
	upgradePointSnapshot  = "Snapshot"
	upgradePointCluster   = "Cluster"
	upgradePointPostCheck = "PostCheck"
)

// upgradeAction is the action to take for the upgrade stage of a workflow.
type upgradeAction int

const (
	// upgradeActionTrigger starts a new upgrade task.
	upgradeActionTrigger upgradeAction = iota
	// upgradeActionRetry resumes the failed upgrade task from the stage where it stopped.
	upgradeActionRetry
	// upgradeActionWait keeps waiting for the upgrade task that is already running.
	upgradeActionWait
)

const (
	// maxTransientErrors is the number of transient errors accumulated by a polling loop before the
	// wait is aborted.
	maxTransientErrors = 5

	// postCheckMaxAttempts and the backoff values control the retry of the post-check request. The
	// server accepts the post-check only after the workflow reflects the finished upgrade stage, which
	// was measured at up to about three minutes on the customer side, so the budget covers roughly
	// four minutes of waiting.
	postCheckMaxAttempts    = 8
	postCheckInitialBackoff = 5 * time.Second
	postCheckMaxBackoff     = 60 * time.Second

	// postCheckReadyTimeout bounds the wait for the upgrade task to be bound to the Cluster point of
	// the workflow. The server was measured to need up to about three minutes to reflect the finished
	// upgrade stage, so the budget keeps more than twice that as the margin for a slow cluster, and it
	// stays independent of the create timeout instead of sharing the whole of it.
	postCheckReadyTimeout = 10 * time.Minute
)

func ResourceClusterUpgrade() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceClusterUpgradeCreate,
		ReadContext:   resourceClusterUpgradeRead,
		UpdateContext: resourceClusterUpgradeUpdate,
		DeleteContext: resourceClusterUpgradeDelete,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
		},

		CustomizeDiff: config.FlexibleForceNew(clusterUpgradeNonUpdatableParams),

		Schema: map[string]*schema.Schema{
			"region": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"cluster_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"target_version": {
				Type:     schema.TypeString,
				Required: true,
			},
			"current_version": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"addons": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"addon_template_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"operation": {
							Type:     schema.TypeString,
							Required: true,
						},
						"version": {
							Type:     schema.TypeString,
							Required: true,
						},
						"values": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"basic_json": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validation.StringIsJSON,
									},
									"custom_json": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validation.StringIsJSON,
									},
									"flavor_json": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validation.StringIsJSON,
									},
								},
							},
						},
					},
				},
			},
			"node_order": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"nodepool_order": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeInt},
			},
			"strategy": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:     schema.TypeString,
							Required: true,
						},
						"in_place_rolling_update": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"user_defined_step": {
										Type:     schema.TypeInt,
										Optional: true,
									},
								}},
						},
					}},
			},
			"skipped_check_item_list": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"resource_selector": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"values": {
										Type:     schema.TypeList,
										Optional: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"operator": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},
					},
				},
			},
			"is_only_upgrade": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					"true", "false",
				}, false),
			},
			"is_snapshot": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"is_postcheck": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			// The ID of the workflow that orchestrates the current upgrade task. It is used to resume
			// an interrupted upgrade instead of starting a new workflow.
			"workflow_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			// The phase of the upgrade workflow. Possible values are: Init, Queuing, Running, Success,
			// Failed, Cancel and Pending. Pending means that one stage of the workflow has failed and
			// the next apply resumes it, while Failed is a workflow phase the server may report as well.
			"workflow_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_force_new": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"true", "false"}, false),
				Description:  utils.SchemaDesc("", utils.SchemaDescInput{Internal: true}),
			},
		},
	}
}

func buildClusterUpgradeCreateOpts(d *schema.ResourceData, targetVersion string) (map[string]interface{}, error) {
	nodeOrder, err := buildClusterUpgradeNodeOrderOpts(d)
	if err != nil {
		return nil, fmt.Errorf("error building node_order Opts: %w", err)
	}

	addons, err := buildClusterUpgradeAddonsOpts(d)
	if err != nil {
		return nil, fmt.Errorf("error building addons Opts: %w", err)
	}

	result := map[string]interface{}{
		"metadata": map[string]interface{}{
			"kind":       "UpgradeTask",
			"apiVersion": "v3",
		},
		"spec": map[string]interface{}{
			"clusterUpgradeAction": map[string]interface{}{
				"addons":        addons,
				"nodeOrder":     nodeOrder,
				"nodePoolOrder": d.Get("nodepool_order"),
				"strategy":      buildClusterUpgradeStrategyOpts(d),
				"targetVersion": targetVersion,
			},
		},
	}

	// The server binds the upgrade task to the Cluster point of the workflow only when this flag is set,
	// and the post-check needs that binding. Without the post-check the flag keeps the previous
	// behaviour: it is sent only when the user sets it explicitly.
	if d.Get("is_postcheck").(bool) {
		result["spec"].(map[string]interface{})["clusterUpgradeAction"].(map[string]interface{})["isOnlyUpgrade"] = true
	} else if v, ok := d.GetOk("is_only_upgrade"); ok {
		parsed, err := strconv.ParseBool(v.(string))
		if err != nil {
			return nil, fmt.Errorf("error parsing the is_only_upgrade field: %w", err)
		}
		result["spec"].(map[string]interface{})["clusterUpgradeAction"].(map[string]interface{})["isOnlyUpgrade"] = parsed
	}

	return result, nil
}

func buildClusterUpgradeAddonsOpts(d *schema.ResourceData) ([]map[string]interface{}, error) {
	addonsRaw := d.Get("addons").([]interface{})
	if len(addonsRaw) == 0 {
		return nil, nil
	}

	result := make([]map[string]interface{}, len(addonsRaw))

	for i, v := range addonsRaw {
		if addon, ok := v.(map[string]interface{}); ok {
			values, err := buildClusterUpgradeAddonsValuesOpts(addon["values"].([]interface{}))
			if err != nil {
				return nil, err
			}
			result[i] = map[string]interface{}{
				"addonTemplateName": addon["addon_template_name"],
				"operation":         addon["operation"],
				"version":           addon["version"],
				"values":            values,
			}
		}
	}
	return result, nil
}

func buildClusterUpgradeAddonsValuesOpts(valuesRaw []interface{}) (map[string]interface{}, error) {
	if len(valuesRaw) == 0 {
		return nil, nil
	}

	if valuesMap, ok := valuesRaw[0].(map[string]interface{}); ok {
		var basic, custom, flavor map[string]interface{}
		if basicJsonRaw := valuesMap["basic_json"].(string); basicJsonRaw != "" {
			err := json.Unmarshal([]byte(basicJsonRaw), &basic)
			if err != nil {
				return nil, fmt.Errorf("error unmarshalling basic json: %s", err)
			}
		}
		if customJsonRaw := valuesMap["custom_json"].(string); customJsonRaw != "" {
			err := json.Unmarshal([]byte(customJsonRaw), &custom)
			if err != nil {
				return nil, fmt.Errorf("error unmarshalling custom json: %s", err)
			}
		}
		if flavorJsonRaw := valuesMap["flavor_json"].(string); flavorJsonRaw != "" {
			err := json.Unmarshal([]byte(flavorJsonRaw), &flavor)
			if err != nil {
				return nil, fmt.Errorf("error unmarshalling flavor json %s", err)
			}
		}

		result := map[string]interface{}{
			"basic":  basic,
			"custom": custom,
			"flavor": flavor,
		}

		return result, nil
	}
	return nil, nil
}

func buildClusterUpgradeNodeOrderOpts(d *schema.ResourceData) (map[string]interface{}, error) {
	nodeOrderRaw := d.Get("node_order").(map[string]interface{})
	if len(nodeOrderRaw) == 0 {
		return nil, nil
	}
	result := make(map[string]interface{}, len(nodeOrderRaw))

	for k, v := range nodeOrderRaw {
		var value []map[string]interface{}
		err := json.Unmarshal([]byte(v.(string)), &value)
		if err != nil {
			return nil, err
		}
		result[k] = value
	}
	return result, nil
}

func buildClusterUpgradeStrategyOpts(d *schema.ResourceData) map[string]interface{} {
	strategyRaw := d.Get("strategy").([]interface{})
	if len(strategyRaw) == 0 {
		return nil
	}

	if strategy, ok := strategyRaw[0].(map[string]interface{}); ok {
		return map[string]interface{}{
			"type":                 strategy["type"],
			"inPlaceRollingUpdate": buildClusterUpgradeInPlaceRollingUpdateOpts(strategy["in_place_rolling_update"].([]interface{})),
		}
	}

	return nil
}

func buildClusterUpgradeInPlaceRollingUpdateOpts(inPlaceRollingUpdateRaw []interface{}) map[string]interface{} {
	if len(inPlaceRollingUpdateRaw) == 0 {
		return nil
	}

	if inPlaceRollingUpdate, ok := inPlaceRollingUpdateRaw[0].(map[string]interface{}); ok {
		return map[string]interface{}{
			"userDefinedStep": utils.ValueIgnoreEmpty(inPlaceRollingUpdate["user_defined_step"]),
		}
	}

	return nil
}

func buildClusterUpgradeSkippedCheckItemListOpts(d *schema.ResourceData) []map[string]interface{} {
	raw := d.Get("skipped_check_item_list").([]interface{})
	if len(raw) == 0 {
		return nil
	}

	result := make([]map[string]interface{}, 0, len(raw))
	for _, v := range raw {
		item, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		obj := map[string]interface{}{
			"name": utils.ValueIgnoreEmpty(item["name"]),
		}
		rsRaw := item["resource_selector"].([]interface{})
		if len(rsRaw) > 0 {
			rs := rsRaw[0].(map[string]interface{})
			obj["resourceSelector"] = map[string]interface{}{
				"key":      rs["key"],
				"values":   rs["values"],
				"operator": rs["operator"],
			}
		}
		result = append(result, obj)
	}
	return result
}

func resourceClusterUpgradeCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	cfg := meta.(*config.Config)
	client, err := cfg.CceV3Client(cfg.GetRegion(d))
	if err != nil {
		return diag.Errorf("error creating CCE v3 client: %s", err)
	}

	// Validate the parameters parsed locally before any backend operation is triggered.
	if err := validateClusterUpgradeParameters(d); err != nil {
		return diag.Errorf("error building the parameters of the CCE cluster upgrade: %s", err)
	}

	// The server binds the upgrade task to the Cluster point of the workflow only when isOnlyUpgrade is
	// true. An explicit false still upgrades the cluster, but the post-check then waits for a binding
	// that never appears, so the combination is refused while nothing has been triggered yet.
	if d.Get("is_postcheck").(bool) {
		if v, ok := d.GetOk("is_only_upgrade"); ok && v.(string) == "false" {
			return diag.Errorf(`the is_postcheck parameter cannot be enabled while is_only_upgrade is ` +
				`explicitly set to "false": the server does not bind the upgrade task to the Cluster point ` +
				`of the upgrade workflow in that combination, so the post-check can never pass. Remove ` +
				`is_only_upgrade or set it to "true" to enable the post-check`)
		}
	}

	// Wait for the cce cluster to become available
	clusterID := d.Get("cluster_id").(string)
	stateCluster := &retry.StateChangeConf{
		Pending:      []string{"PENDING"},
		Target:       []string{"COMPLETED"},
		Refresh:      clusterStateRefreshFunc(client, clusterID, []string{"Available"}),
		Timeout:      d.Timeout(schema.TimeoutCreate),
		Delay:        5 * time.Second,
		PollInterval: 5 * time.Second,
	}
	_, err = stateCluster.WaitForStateContext(ctx)
	if err != nil {
		return diag.Errorf("error waiting for CCE cluster to become available: %s", err)
	}

	currentVersion := d.Get("current_version").(string)
	targetVersion := d.Get("target_version").(string)

	// Resume the interrupted upgrade on the existing workflow, or create a new one.
	workflow, err := prepareClusterUpgradeWorkflow(client, clusterID, currentVersion, targetVersion,
		d.Get("is_postcheck").(bool))
	if err != nil {
		return diag.Errorf("error preparing the CCE cluster upgrade workflow: %s", err)
	}

	exactCurrentVersion := workflow.Spec.ClusterVersion
	exactTargetVersion := workflow.Spec.TargetVersion
	if exactCurrentVersion == "" || exactTargetVersion == "" {
		return diag.Errorf("unable to get clusterVersion or targetVersion in workflow response: %#v", *workflow)
	}
	if workflow.Metadata.UID != "" {
		if err := d.Set("workflow_id", workflow.Metadata.UID); err != nil {
			log.Printf("[WARN] error setting the workflow_id attribute: %s", err)
		}
	}

	// precheck, the previous result is reused only when it succeeded and has not expired
	if shouldRunPreCheck(workflow) {
		createPreCheckResp, err := createPreCheck(client, clusterID, exactCurrentVersion, exactTargetVersion,
			buildClusterUpgradeSkippedCheckItemListOpts(d))
		if err != nil {
			return diag.Errorf("error creating CCE cluster precheck: %s", err)
		}
		preCheckTaskId := utils.PathSearch("metadata.uid", createPreCheckResp, "").(string)
		err = clusterPreCheckForStateCompleted(ctx, client, clusterID, preCheckTaskId, d.Timeout(schema.TimeoutCreate))
		if err != nil {
			return diag.Errorf("error waiting for cluster precheck to complete: %s", err)
		}
	}

	// cluster snapshot, skip it when the previous one has already succeeded
	if d.Get("is_snapshot").(bool) && !isUpgradePointSucceeded(workflow, upgradePointSnapshot) {
		createSnapshotResp, err := createSnapshot(client, clusterID)
		if err != nil {
			return diag.Errorf("error creating CCE cluster snapshot: %s", err)
		}
		snapTaskId := utils.PathSearch("uid", createSnapshotResp, "").(string)
		err = clusterSnapshotWaitingForStateCompleted(ctx, client, clusterID, snapTaskId, d.Timeout(schema.TimeoutCreate))
		if err != nil {
			return diag.Errorf("error waiting for cluster snapshot task to complete: %s", err)
		}
	}

	// cluster upgrade, an interrupted task is resumed from the stage where it stopped
	upgradeSucceeded := isUpgradePointSucceeded(workflow, upgradePointCluster)
	action, upgradeTaskID := resolveUpgradeAction(workflow)
	switch action {
	case upgradeActionRetry:
		log.Printf("[DEBUG] resuming the failed CCE cluster upgrade task %s", upgradeTaskID)
		retriedTaskID, retryErr := retryClusterUpgrade(client, clusterID)
		if retryErr != nil {
			return diag.Errorf("error resuming the failed CCE cluster upgrade task: %s", retryErr)
		}
		if retriedTaskID != "" {
			upgradeTaskID = retriedTaskID
		}
	case upgradeActionTrigger:
		upgradeTaskID, err = createClusterUpgradeTask(client, d, clusterID, exactTargetVersion)
		if err != nil {
			return diag.Errorf("error upgrading CCE cluster: %s", err)
		}
	default:
		log.Printf("[DEBUG] the CCE cluster upgrade task %s is still in progress, wait for it", upgradeTaskID)
	}

	if upgradeTaskID == "" {
		return diag.Errorf("unable to get the ID of the CCE cluster upgrade task: %#v", workflow)
	}
	d.SetId(upgradeTaskID)

	if !upgradeSucceeded {
		err = clusterUpgradeWaitingForStateCompleted(ctx, client, clusterID, upgradeTaskID, d.Timeout(schema.TimeoutCreate))
		if err != nil {
			return diag.Errorf("error waiting for upgrading cluster task to complete: %s", err)
		}
	}

	// postcheck
	if d.Get("is_postcheck").(bool) && !isUpgradePointSucceeded(workflow, upgradePointPostCheck) {
		err = waitForPostCheckReady(ctx, client, clusterID, workflow.Metadata.UID, exactTargetVersion,
			postCheckReadyTimeout)
		if err != nil {
			return diag.Errorf("error waiting for the CCE cluster upgrade to be ready for the post-check "+
				"(bounded to %s): %s", postCheckReadyTimeout, err)
		}

		err = checkoutAfterUpgrade(ctx, client, clusterID, exactCurrentVersion, exactTargetVersion)
		if err != nil {
			return diag.FromErr(err)
		}
	}

	return resourceClusterUpgradeRead(ctx, d, meta)
}

// prepareClusterUpgradeWorkflow resumes the latest resumable workflow that targets the requested
// version, otherwise a new workflow is created. The server rejects a new workflow while the previous
// one has not been finished.
func prepareClusterUpgradeWorkflow(client *golangsdk.ServiceClient, clusterID, currentVersion,
	targetVersion string, needPostCheck bool) (*upgradeWorkflow, error) {
	workflows, err := listClusterUpgradeWorkflows(client, clusterID)
	if err != nil {
		return nil, err
	}

	if workflow := findResumableUpgradeWorkflow(workflows, currentVersion, targetVersion); workflow != nil {
		log.Printf("[DEBUG] resuming the CCE cluster upgrade workflow %s", workflow.Metadata.UID)
		return workflow, nil
	}

	// The upgrade already succeeded but the post-check did not: reuse that workflow to run the
	// post-check only, instead of starting another upgrade of the same versions.
	if needPostCheck {
		if workflow := findWorkflowWithPendingPostCheck(workflows, currentVersion, targetVersion); workflow != nil {
			log.Printf("[DEBUG] reusing the finished CCE cluster upgrade workflow %s to run the post-check",
				workflow.Metadata.UID)
			return workflow, nil
		}
	}

	return createWorkflow(client, clusterID, currentVersion, targetVersion)
}

// findUpgradeWorkflowByUID returns the workflow with the given UID, or nil when it is absent.
func findUpgradeWorkflowByUID(workflows []*upgradeWorkflow, uid string) *upgradeWorkflow {
	if uid == "" {
		return nil
	}
	for _, workflow := range workflows {
		if workflow.Metadata.UID == uid {
			return workflow
		}
	}
	return nil
}

// findWorkflowWithPendingPostCheck returns the latest workflow of the requested versions whose
// upgrade stage succeeded while its post-check stage did not. It only considers that single latest
// match: when it is not reusable, an older workflow of the same versions is not considered either.
func findWorkflowWithPendingPostCheck(workflows []*upgradeWorkflow, currentVersion,
	targetVersion string) *upgradeWorkflow {
	for i := len(workflows) - 1; i >= 0; i-- {
		workflow := workflows[i]
		if !isVersionMatched(targetVersion, workflow.Spec.TargetVersion) {
			continue
		}
		if currentVersion != "" && !isVersionMatched(currentVersion, workflow.Spec.ClusterVersion) {
			continue
		}
		if workflow.Status.Phase != workflowPhaseSuccess {
			return nil
		}

		if !isUpgradePointSucceeded(workflow, upgradePointCluster) ||
			isUpgradePointSucceeded(workflow, upgradePointPostCheck) {
			return nil
		}
		return workflow
	}
	return nil
}

// createClusterUpgradeTask triggers a new upgrade task.
func createClusterUpgradeTask(client *golangsdk.ServiceClient, d *schema.ResourceData, clusterID,
	targetVersion string) (string, error) {
	createOpts, err := buildClusterUpgradeCreateOpts(d, targetVersion)
	if err != nil {
		return "", fmt.Errorf("error building the parameters of the CCE cluster upgrade: %w", err)
	}

	var (
		createClusterUpgradeHttpUrl = "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgrade"
	)

	createClusterUpgradePath := client.Endpoint + createClusterUpgradeHttpUrl
	createClusterUpgradePath = strings.ReplaceAll(createClusterUpgradePath, "{project_id}", client.ProjectID)
	createClusterUpgradePath = strings.ReplaceAll(createClusterUpgradePath, "{cluster_id}", clusterID)

	createClusterUpgradeOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
		JSONBody:         utils.RemoveNil(createOpts),
	}

	createClusterUpgradeResp, err := client.Request("POST",
		createClusterUpgradePath, &createClusterUpgradeOpt)
	if err != nil {
		return "", err
	}

	createClusterUpgradeRespBody, err := utils.FlattenResponse(createClusterUpgradeResp)
	if err != nil {
		return "", err
	}

	taskID := utils.PathSearch("metadata.uid", createClusterUpgradeRespBody, "").(string)
	if taskID == "" {
		return "", fmt.Errorf("task_id is not found in the response of the upgrade interface")
	}
	return taskID, nil
}

// retryClusterUpgrade asks the server to resume the latest failed upgrade task. The server answers
// with an empty body and keeps the same task ID, so the recorded ID stays pollable; a non-empty uid,
// if ever returned, is used instead.
func retryClusterUpgrade(client *golangsdk.ServiceClient, clusterID string) (string, error) {
	retryHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgrade/retry"
	retryPath := client.Endpoint + retryHttpUrl
	retryPath = strings.ReplaceAll(retryPath, "{project_id}", client.ProjectID)
	retryPath = strings.ReplaceAll(retryPath, "{cluster_id}", clusterID)

	retryOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
	}
	retryResp, err := client.Request("POST", retryPath, &retryOpt)
	if err != nil {
		return "", err
	}

	retryRespBody, err := utils.FlattenResponse(retryResp)
	if err != nil {
		// An empty body is the normal answer: the retry resumes the recorded task, so this is not
		// worth a warning.
		log.Printf("[DEBUG] the retry response of cluster %s carries no body: %s", clusterID, err)
		return "", nil
	}
	return utils.PathSearch("metadata.uid", retryRespBody, "").(string), nil
}

// upgradePoint is one stage of an upgrade workflow.
type upgradePoint struct {
	TaskType        string `json:"taskType"`
	Status          string `json:"status"`
	TaskID          string `json:"taskID"`
	ExpireTimeStamp string `json:"expireTimeStamp"`
}

// upgradeWorkflow is the part of the upgrade workflow response the resource depends on.
type upgradeWorkflow struct {
	Metadata struct {
		UID string `json:"uid"`
	} `json:"metadata"`
	Spec struct {
		ClusterVersion string `json:"clusterVersion"`
		TargetVersion  string `json:"targetVersion"`
	} `json:"spec"`
	Status struct {
		Phase         string         `json:"phase"`
		PointStatuses []upgradePoint `json:"pointStatuses"`
	} `json:"status"`
}

// parseUpgradeWorkflow is the single conversion from a raw workflow response to the typed form. A
// failure is returned instead of being read as empty values, so an unexpected response stops the
// operation with the decoding error as its cause.
func parseUpgradeWorkflow(raw interface{}) (*upgradeWorkflow, error) {
	rawJSON, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("error encoding the CCE cluster upgrade workflow response: %w", err)
	}

	var workflow upgradeWorkflow
	if err := json.Unmarshal(rawJSON, &workflow); err != nil {
		return nil, fmt.Errorf("error decoding the CCE cluster upgrade workflow response: %w", err)
	}
	return &workflow, nil
}

// parseUpgradeWorkflows converts the items of a workflow list response.
func parseUpgradeWorkflows(items []interface{}) ([]*upgradeWorkflow, error) {
	workflows := make([]*upgradeWorkflow, 0, len(items))
	for _, item := range items {
		workflow, err := parseUpgradeWorkflow(item)
		if err != nil {
			return nil, err
		}
		workflows = append(workflows, workflow)
	}
	return workflows, nil
}

// findUpgradePoint returns the stage with the requested type, nil when the workflow does not carry it.
func findUpgradePoint(workflow *upgradeWorkflow, pointType string) *upgradePoint {
	if workflow == nil {
		return nil
	}
	for i := range workflow.Status.PointStatuses {
		if workflow.Status.PointStatuses[i].TaskType == pointType {
			return &workflow.Status.PointStatuses[i]
		}
	}
	return nil
}

// listClusterUpgradeWorkflows queries all upgrade workflows of a cluster. The server returns the
// items sorted by creation time in ascending order, so the latest workflow is the last element.
func listClusterUpgradeWorkflows(client *golangsdk.ServiceClient, clusterID string) ([]*upgradeWorkflow, error) {
	listHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgradeworkflows"
	listPath := client.Endpoint + listHttpUrl
	listPath = strings.ReplaceAll(listPath, "{project_id}", client.ProjectID)
	listPath = strings.ReplaceAll(listPath, "{cluster_id}", clusterID)

	listOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
	}
	listResp, err := client.Request("GET", listPath, &listOpt)
	if err != nil {
		return nil, err
	}

	listRespBody, err := utils.FlattenResponse(listResp)
	if err != nil {
		return nil, err
	}

	items, ok := utils.PathSearch("items", listRespBody, make([]interface{}, 0)).([]interface{})
	if !ok {
		return nil, fmt.Errorf("unable to parse the workflow list from the response")
	}
	return parseUpgradeWorkflows(items)
}

// getClusterUpgradeWorkflow queries the detail of a specified upgrade workflow.
func getClusterUpgradeWorkflow(client *golangsdk.ServiceClient, clusterID, workflowID string) (*upgradeWorkflow, error) {
	getHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgradeworkflows/{workflow_id}"
	getPath := client.Endpoint + getHttpUrl
	getPath = strings.ReplaceAll(getPath, "{project_id}", client.ProjectID)
	getPath = strings.ReplaceAll(getPath, "{cluster_id}", clusterID)
	getPath = strings.ReplaceAll(getPath, "{workflow_id}", workflowID)

	getOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
	}
	getResp, err := client.Request("GET", getPath, &getOpt)
	if err != nil {
		return nil, err
	}

	workflowBody, err := utils.FlattenResponse(getResp)
	if err != nil {
		return nil, err
	}
	return parseUpgradeWorkflow(workflowBody)
}

// isVersionMatched reports whether the recorded version matches the requested one. The server
// normalizes a short version request ("v1.37") into a full release ("v1.37.2-r0"), so the requested
// version is treated as a prefix only when it ends at a version separator.
func isVersionMatched(requested, recorded string) bool {
	if requested == recorded {
		return true
	}
	if requested == "" || recorded == "" || !strings.HasPrefix(recorded, requested) {
		return false
	}
	rest := recorded[len(requested):]
	return strings.HasPrefix(rest, ".") || strings.HasPrefix(rest, "-")
}

// findResumableUpgradeWorkflow returns the latest workflow that targets the requested version and is
// still resumable. The server refuses to create a new workflow while the previous one is neither
// succeeded nor cancelled, so an interrupted upgrade must be resumed on the existing workflow.
func findResumableUpgradeWorkflow(workflows []*upgradeWorkflow, currentVersion, targetVersion string) *upgradeWorkflow {
	for i := len(workflows) - 1; i >= 0; i-- {
		workflow := workflows[i]
		if !isVersionMatched(targetVersion, workflow.Spec.TargetVersion) {
			continue
		}
		// The server requires the requested versions to match the recorded ones, so a workflow started
		// from another version is not reused.
		if currentVersion != "" && !isVersionMatched(currentVersion, workflow.Spec.ClusterVersion) {
			continue
		}
		// The list is ordered by creation time, so the first workflow that matches the requested
		// versions is the latest one for them. When it is already in a terminal phase, the upgrade it
		// records is over, and an older failed workflow of the same versions must not be resumed.
		switch workflow.Status.Phase {
		case workflowPhaseInit, workflowPhaseQueuing, workflowPhaseRunning, workflowPhasePending, workflowPhaseFailed:
			return workflow
		}
		return nil
	}
	return nil
}

// getUpgradePointStatus returns the status and the task ID of a specified stage in the workflow.
func getUpgradePointStatus(workflow *upgradeWorkflow, pointType string) (string, string) {
	point := findUpgradePoint(workflow, pointType)
	if point == nil {
		return "", ""
	}
	return point.Status, point.TaskID
}

// isUpgradePointSucceeded reports whether the specified stage has already been executed successfully.
func isUpgradePointSucceeded(workflow *upgradeWorkflow, pointType string) bool {
	status, _ := getUpgradePointStatus(workflow, pointType)
	return status == workflowPhaseSuccess
}

// shouldRunPreCheck reports whether the pre-check stage must be triggered before the upgrade. The
// pre-check is never triggered once the upgrade stage carries a task: the server refuses a new
// pre-check in that case, and the upgrade task is resumed by the retry interface instead.
func shouldRunPreCheck(workflow *upgradeWorkflow) bool {
	if _, taskID := getUpgradePointStatus(workflow, upgradePointCluster); taskID != "" {
		return false
	}
	return !isUpgradePointSucceeded(workflow, upgradePointPreCheck) ||
		isUpgradePointExpired(workflow, upgradePointPreCheck)
}

// resolveUpgradeAction decides how the upgrade stage is driven from the state recorded in the workflow.
// A stage that already carries a task is never triggered again, it is either resumed or waited for.
func resolveUpgradeAction(workflow *upgradeWorkflow) (upgradeAction, string) {
	status, taskID := getUpgradePointStatus(workflow, upgradePointCluster)
	if status == workflowPhaseSuccess {
		return upgradeActionWait, taskID
	}
	if taskID == "" {
		return upgradeActionTrigger, ""
	}

	switch status {
	case workflowPhaseFailed:
		return upgradeActionRetry, taskID
	default:
		return upgradeActionWait, taskID
	}
}

// isUpgradePointExpired reports whether the deadline of the specified stage has passed. The server
// keeps a pre-check result valid for one hour and refuses to start an upgrade with an expired one,
// so the pre-check has to be executed again in that case.
func isUpgradePointExpired(workflow *upgradeWorkflow, pointType string) bool {
	point := findUpgradePoint(workflow, pointType)
	if point == nil || point.ExpireTimeStamp == "" {
		return false
	}

	expireAt, err := time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", point.ExpireTimeStamp)
	if err != nil {
		log.Printf("[WARN] unable to parse the expire time of the %s stage: %s", pointType, err)
		return false
	}
	return time.Now().After(expireAt)
}

// validateClusterUpgradeParameters validates the parameters that are parsed locally before any
// backend operation is triggered, so an invalid request does not leave a useless workflow behind.
func validateClusterUpgradeParameters(d *schema.ResourceData) error {
	if _, err := buildClusterUpgradeNodeOrderOpts(d); err != nil {
		return fmt.Errorf("error building node_order Opts: %w", err)
	}
	if _, err := buildClusterUpgradeAddonsOpts(d); err != nil {
		return fmt.Errorf("error building addons Opts: %w", err)
	}
	return nil
}

func createWorkflow(client *golangsdk.ServiceClient, clusterID, currentVersion, targetVersion string) (*upgradeWorkflow, error) {
	workflowHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgradeworkflows"
	workflowPath := client.Endpoint + workflowHttpUrl
	workflowPath = strings.ReplaceAll(workflowPath, "{project_id}", client.ProjectID)
	workflowPath = strings.ReplaceAll(workflowPath, "{cluster_id}", clusterID)

	workflowOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
		JSONBody: map[string]interface{}{
			"kind":       "WorkFlowTask",
			"apiVersion": "v3",
			"spec": map[string]interface{}{
				"clusterID":      clusterID,
				"clusterVersion": currentVersion,
				"targetVersion":  targetVersion,
			},
		},
	}
	workflowResp, err := client.Request("POST", workflowPath, &workflowOpt)
	if err != nil {
		return nil, fmt.Errorf("error preccheck CCE cluster: %s", err)
	}

	workflowBody, err := utils.FlattenResponse(workflowResp)
	if err != nil {
		return nil, err
	}
	return parseUpgradeWorkflow(workflowBody)
}

func createPreCheck(client *golangsdk.ServiceClient, clusterID, currentVersion, targetVersion string,
	skippedCheckItemList []map[string]interface{}) (interface{}, error) {
	preCheckHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/precheck"
	preCheckPath := client.Endpoint + preCheckHttpUrl
	preCheckPath = strings.ReplaceAll(preCheckPath, "{project_id}", client.ProjectID)
	preCheckPath = strings.ReplaceAll(preCheckPath, "{cluster_id}", clusterID)

	preCheckOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
		JSONBody: utils.RemoveNil(map[string]interface{}{
			"kind":       "PreCheckTask",
			"apiVersion": "v3",
			"spec": map[string]interface{}{
				"clusterID":            clusterID,
				"clusterVersion":       currentVersion,
				"targetVersion":        targetVersion,
				"skippedCheckItemList": skippedCheckItemList,
			},
		}),
	}
	preCheckResp, err := client.Request("POST", preCheckPath, &preCheckOpt)
	if err != nil {
		return nil, fmt.Errorf("error precheck CCE cluster: %s", err)
	}

	return utils.FlattenResponse(preCheckResp)
}

func clusterPreCheckForStateCompleted(ctx context.Context, client *golangsdk.ServiceClient,
	clusterID, preCheckTaskId string, t time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending:      []string{"PENDING"},
		Target:       []string{"COMPLETED"},
		Refresh:      refreshClusterPreCheckState(client, clusterID, preCheckTaskId),
		Timeout:      t,
		Delay:        10 * time.Second,
		PollInterval: 10 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// isClientError reports whether the error is a client-side failure that another attempt cannot fix.
// The timeout (408) and rate limit (429) codes are deliberately absent: both are transient.
func isClientError(err error) bool {
	var (
		err400 golangsdk.ErrDefault400
		err401 golangsdk.ErrDefault401
		err403 golangsdk.ErrDefault403
		err404 golangsdk.ErrDefault404
		err405 golangsdk.ErrDefault405
		err409 golangsdk.ErrDefault409
	)
	return errors.As(err, &err400) || errors.As(err, &err401) || errors.As(err, &err403) ||
		errors.As(err, &err404) || errors.As(err, &err405) || errors.As(err, &err409)
}

// classifyRetry reports whether the error is worth another attempt: a server-side failure (5xx) or a
// network error is retryable, while a client-side failure (4xx) is not. The gateway may produce a
// status (such as 504) that has no dedicated error type, so the response code is checked as well.
func classifyRetry(err error) bool {
	if err == nil {
		return false
	}

	var (
		err408  golangsdk.ErrDefault408
		err429  golangsdk.ErrDefault429
		err500  golangsdk.ErrDefault500
		err502  golangsdk.ErrDefault502
		err503  golangsdk.ErrDefault503
		respErr golangsdk.ErrUnexpectedResponseCode
		netErr  net.Error
	)
	switch {
	case errors.As(err, &err408), errors.As(err, &err429):
		// A request timeout or a rate limit is transient: wait for the next poll instead of failing.
		return true
	case errors.As(err, &err500), errors.As(err, &err502), errors.As(err, &err503):
		return true
	case errors.As(err, &respErr):
		return respErr.Actual >= 500 && respErr.Actual < 600
	case isClientError(err):
		return false
	case errors.As(err, &netErr):
		return true
	}

	return false
}

// isTransientError reports whether a failed poll can be retried on the next poll. Besides the common
// classification, the transport may report a reset connection as a plain text error.
func isTransientError(err error) bool {
	if classifyRetry(err) {
		return true
	}
	if err == nil || isClientError(err) {
		return false
	}

	return strings.Contains(err.Error(), "connection reset by peer")
}

// collectPreCheckFailures builds a readable message from the failed items of a pre-check task. The
// server leaves the top-level message empty when a pre-check fails, the failed items are held by the
// per-check status blocks instead.
func collectPreCheckFailures(task interface{}) string {
	blocks := []string{
		"status.clusterCheckStatus.itemsStatus",
		"status.addonCheckStatus.itemsStatus",
		"status.nodeCheckStatus.nodeStageStatus",
	}

	failures := make([]string, 0)
	for _, block := range blocks {
		items, ok := utils.PathSearch(block, task, make([]interface{}, 0)).([]interface{})
		if !ok {
			continue
		}
		for _, item := range items {
			if utils.PathSearch("phase", item, "").(string) != workflowPhaseFailed {
				continue
			}
			name := utils.PathSearch("name", item, "").(string)
			message := utils.PathSearch("message", item, "").(string)
			if name == "" && message == "" {
				// An item without any readable field is skipped, otherwise the error would carry only
				// punctuation and the fallback message would never be reached.
				continue
			}
			failures = append(failures, fmt.Sprintf("%s (%s, %s): %s",
				name,
				utils.PathSearch("group", item, "").(string),
				utils.PathSearch("kind", item, "").(string),
				message))
		}
	}

	if len(failures) > 0 {
		return strings.Join(failures, "; ")
	}
	if message := utils.PathSearch("status.message", task, "").(string); message != "" {
		return message
	}
	return "pre-check failed and the server returned no detail"
}

// collectUpgradeFailures builds a readable message from the failed items and sub-items of an upgrade
// task. The task stages are carried by spec.items (status.items is not part of the response).
func collectUpgradeFailures(task interface{}) string {
	items, ok := utils.PathSearch("spec.items", task, make([]interface{}, 0)).([]interface{})
	if !ok {
		return "the upgrade task failed and the server returned no detail"
	}

	failures := make([]string, 0)
	for _, item := range items {
		if utils.PathSearch("status", item, "").(string) == workflowPhaseFailed {
			if name := utils.PathSearch("type", item, "").(string); name != "" {
				failures = append(failures, name)
			}
		}
		subItems, ok := utils.PathSearch("subItems", item, make([]interface{}, 0)).([]interface{})
		if !ok {
			continue
		}
		for _, subItem := range subItems {
			if utils.PathSearch("status", subItem, "").(string) != workflowPhaseFailed {
				continue
			}
			name := utils.PathSearch("type", subItem, "").(string)
			message := utils.PathSearch("message", subItem, "").(string)
			if name == "" && message == "" {
				// Nothing readable is reported for this stage, skip it so that the fallback message
				// is used instead of an empty entry.
				continue
			}
			failures = append(failures, fmt.Sprintf("%s: %s", name, message))
		}
	}

	if len(failures) > 0 {
		return strings.Join(failures, "; ")
	}
	if message := utils.PathSearch("status.message", task, "").(string); message != "" {
		return message
	}
	return "the upgrade task failed and the server returned no detail"
}

// isPostCheckRetryable reports whether the failed confirmation can be retried. Only a server-side
// failure or a network error is retryable: the server answers HTTP 500 with CCE_CM.0101 while its own
// state is still being synchronized right after the upgrade. A client error is never retried.
func isPostCheckRetryable(err error) bool {
	if classifyRetry(err) {
		return true
	}
	if err == nil || isClientError(err) {
		return false
	}

	// A 2xx response with a non-success phase may still carry the state synchronization code.
	return strings.Contains(err.Error(), "CCE_CM.0101")
}

// shouldRetryTransient decides whether a failed poll can be retried. The counter records how many
// transient errors the current wait has already tolerated, client errors are never retried.
func shouldRetryTransient(counter *int, stage string, err error) bool {
	if !isTransientError(err) || *counter >= maxTransientErrors {
		return false
	}
	*counter++
	log.Printf("[DEBUG] transient error while polling the %s task (%d/%d), retry on the next poll: %s",
		stage, *counter, maxTransientErrors, err)
	return true
}

func refreshClusterPreCheckState(client *golangsdk.ServiceClient, clusterID, preCheckTaskId string) retry.StateRefreshFunc {
	transientErrors := 0
	return func() (interface{}, string, error) {
		preCheckTaskHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/precheck/tasks/{task_id}"
		preCheckTaskPath := client.Endpoint + preCheckTaskHttpUrl
		preCheckTaskPath = strings.ReplaceAll(preCheckTaskPath, "{project_id}", client.ProjectID)
		preCheckTaskPath = strings.ReplaceAll(preCheckTaskPath, "{cluster_id}", clusterID)
		preCheckTaskPath = strings.ReplaceAll(preCheckTaskPath, "{task_id}", preCheckTaskId)

		preCheckTaskOpt := golangsdk.RequestOpts{
			KeepResponseBody: true,
		}
		preCheckTaskResp, err := client.Request("GET", preCheckTaskPath, &preCheckTaskOpt)
		if err != nil {
			if shouldRetryTransient(&transientErrors, "pre-check", err) {
				return nil, "PENDING", nil
			}
			return nil, "ERROR", err
		}

		preCheckTaskRespBody, err := utils.FlattenResponse(preCheckTaskResp)
		if err != nil {
			if shouldRetryTransient(&transientErrors, "pre-check", err) {
				return nil, "PENDING", nil
			}
			return nil, "ERROR", err
		}
		status := utils.PathSearch("status.phase", preCheckTaskRespBody, "").(string)

		targetStatus := []string{
			"Success",
		}
		if utils.StrSliceContains(targetStatus, status) {
			return preCheckTaskRespBody, "COMPLETED", nil
		}

		unexpectedStatus := []string{
			"Failed", "Error",
		}
		if utils.StrSliceContains(unexpectedStatus, status) {
			return preCheckTaskRespBody, status,
				fmt.Errorf("CCE cluster pre-check failed: %s", collectPreCheckFailures(preCheckTaskRespBody))
		}
		return preCheckTaskRespBody, "PENDING", nil
	}
}

func clusterSnapshotWaitingForStateCompleted(ctx context.Context, client *golangsdk.ServiceClient,
	clusterID, snapTaskId string, t time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending:      []string{"PENDING"},
		Target:       []string{"COMPLETED"},
		Refresh:      refreshClusterSnapshotState(client, clusterID, snapTaskId),
		Timeout:      t,
		Delay:        10 * time.Second,
		PollInterval: 10 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func refreshClusterSnapshotState(client *golangsdk.ServiceClient, clusterID, snapTaskId string) retry.StateRefreshFunc {
	transientErrors := 0
	return func() (interface{}, string, error) {
		snapshotTaskHttpUrl := "api/v3.1/projects/{project_id}/clusters/{cluster_id}/operation/snapshot/tasks"
		snapshotTaskPath := client.Endpoint + snapshotTaskHttpUrl
		snapshotTaskPath = strings.ReplaceAll(snapshotTaskPath, "{project_id}", client.ProjectID)
		snapshotTaskPath = strings.ReplaceAll(snapshotTaskPath, "{cluster_id}", clusterID)

		snapshotTaskOpt := golangsdk.RequestOpts{
			KeepResponseBody: true,
		}
		snapshotTaskResp, err := client.Request("GET", snapshotTaskPath, &snapshotTaskOpt)
		if err != nil {
			if shouldRetryTransient(&transientErrors, "cluster snapshot", err) {
				return nil, "PENDING", nil
			}
			return nil, "ERROR", err
		}

		snapshotTaskRespBody, err := utils.FlattenResponse(snapshotTaskResp)
		if err != nil {
			if shouldRetryTransient(&transientErrors, "cluster snapshot", err) {
				return nil, "PENDING", nil
			}
			return nil, "ERROR", err
		}
		expression := fmt.Sprintf("items[?metadata.uid=='%s']|[0].status.phase", snapTaskId)
		status := utils.PathSearch(expression, snapshotTaskRespBody, "").(string)

		targetStatus := []string{
			"Success",
		}
		if utils.StrSliceContains(targetStatus, status) {
			return snapshotTaskRespBody, "COMPLETED", nil
		}

		unexpectedStatus := []string{
			"Failed",
		}
		if utils.StrSliceContains(unexpectedStatus, status) {
			return snapshotTaskRespBody, status, nil
		}
		return snapshotTaskRespBody, "PENDING", nil
	}
}

func createSnapshot(client *golangsdk.ServiceClient, clusterID string) (interface{}, error) {
	createSnapshotHttpUrl := "api/v3.1/projects/{project_id}/clusters/{cluster_id}/operation/snapshot"
	createSnapshotPath := client.Endpoint + createSnapshotHttpUrl
	createSnapshotPath = strings.ReplaceAll(createSnapshotPath, "{project_id}", client.ProjectID)
	createSnapshotPath = strings.ReplaceAll(createSnapshotPath, "{cluster_id}", clusterID)

	createSnapshotOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
	}
	createSnapshotResp, err := client.Request("POST", createSnapshotPath, &createSnapshotOpt)
	if err != nil {
		return nil, err
	}

	return utils.FlattenResponse(createSnapshotResp)
}

// waitForPostCheckReady waits until the latest workflow reports the upgrade stage as succeeded. The
// post-check validates the Cluster point of the workflow snapshot rather than the upgrade task itself,
// so the workflow has to reflect the finished stage before the post-check is triggered.
func waitForPostCheckReady(ctx context.Context, client *golangsdk.ServiceClient, clusterID, workflowID,
	targetVersion string, t time.Duration) error {
	transientErrors := 0
	stateConf := &retry.StateChangeConf{
		Pending: []string{"PENDING"},
		Target:  []string{"COMPLETED"},
		Refresh: func() (interface{}, string, error) {
			workflows, err := listClusterUpgradeWorkflows(client, clusterID)
			if err != nil {
				if shouldRetryTransient(&transientErrors, "post-check readiness", err) {
					return nil, "PENDING", nil
				}
				return nil, "ERROR", err
			}
			if len(workflows) == 0 {
				return nil, "PENDING", nil
			}

			// Check the workflow the upgrade was recorded on. Another workflow of a different version
			// may be newer, and its binding says nothing about this one.
			workflow := findUpgradeWorkflowByUID(workflows, workflowID)
			if workflow == nil {
				if workflowID != "" {
					// The recorded workflow is not listed yet, or is not listed any more. Judging another
					// workflow here would mix up two different upgrades, so keep waiting.
					return nil, "PENDING", nil
				}
				workflow = findLatestUpgradeWorkflowByVersion(workflows, targetVersion)
			}
			if workflow == nil {
				return nil, "PENDING", nil
			}
			status, taskID := getUpgradePointStatus(workflow, upgradePointCluster)
			switch {
			case taskID == "":
				// The recorded upgrade is not bound to a workflow yet, keep waiting.
				return workflow, "PENDING", nil
			case status == workflowPhaseSuccess:
				return workflow, "COMPLETED", nil
			case status == workflowPhaseFailed:
				return workflow, status, fmt.Errorf("the upgrade stage of the workflow %s is failed",
					workflow.Metadata.UID)
			}
			return workflow, "PENDING", nil
		},
		Timeout:      t,
		Delay:        5 * time.Second,
		PollInterval: 10 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// nextPostCheckBackoff returns the next backoff of the post-check retry, capped at the given maximum.
func nextPostCheckBackoff(current, maxBackoff time.Duration) time.Duration {
	next := current * 2
	if next > maxBackoff {
		next = maxBackoff
	}
	return next
}

// retryPostCheck calls the request until it succeeds, a non-retryable error occurs or the attempt
// budget is exhausted. The wait between the attempts is parameterized so that the loop itself can be
// verified without real delay.
func retryPostCheck(ctx context.Context, attempts int, initialBackoff, maxBackoff time.Duration,
	request func() error) error {
	backoff := initialBackoff
	var lastErr error

	for attempt := 1; attempt <= attempts; attempt++ {
		lastErr = request()
		if lastErr == nil {
			return nil
		}
		if attempt == attempts || !isPostCheckRetryable(lastErr) {
			break
		}

		log.Printf("[DEBUG] the confirmation of the CCE cluster upgrade is not ready (attempt %d/%d), retry after %s: %s",
			attempt, attempts, backoff, lastErr)

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return ctx.Err()
		}
		backoff = nextPostCheckBackoff(backoff, maxBackoff)
	}

	if isPostCheckRetryable(lastErr) {
		return fmt.Errorf("error confirmation after CCE cluster upgrade (after %d attempts): %w",
			attempts, lastErr)
	}
	return lastErr
}

// checkoutAfterUpgrade confirms the upgraded cluster. The server answers HTTP 500 with CCE_CM.0101
// while its own state is still being synchronized, so the request is retried with a bounded backoff.
func checkoutAfterUpgrade(ctx context.Context, client *golangsdk.ServiceClient, clusterID, currentVersion,
	targetVersion string) error {
	return retryPostCheck(ctx, postCheckMaxAttempts, postCheckInitialBackoff, postCheckMaxBackoff,
		func() error {
			return requestPostCheck(client, clusterID, currentVersion, targetVersion)
		})
}

func requestPostCheck(client *golangsdk.ServiceClient, clusterID, currentVersion, targetVersion string) error {
	postCheckHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/postcheck"
	postCheckPath := client.Endpoint + postCheckHttpUrl
	postCheckPath = strings.ReplaceAll(postCheckPath, "{project_id}", client.ProjectID)
	postCheckPath = strings.ReplaceAll(postCheckPath, "{cluster_id}", clusterID)

	postCheckOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
		JSONBody: map[string]interface{}{
			"kind":       "PostCheckTask",
			"apiVersion": "v3",
			"spec": map[string]interface{}{
				"clusterID":      clusterID,
				"clusterVersion": currentVersion,
				"targetVersion":  targetVersion,
			},
		},
	}
	postCheckResp, err := client.Request("POST", postCheckPath, &postCheckOpt)
	if err != nil {
		return fmt.Errorf("error confirmation after CCE cluster upgrade: %w", err)
	}

	postCheckRespBody, err := utils.FlattenResponse(postCheckResp)
	if err != nil {
		return err
	}

	status := utils.PathSearch("status.phase", postCheckRespBody, "").(string)
	if status != "Success" {
		return fmt.Errorf("error confirmation after CCE cluster upgrade: %s (code: %s, message: %s)", status,
			utils.PathSearch("error_code", postCheckRespBody, "").(string),
			utils.PathSearch("status.message", postCheckRespBody, "").(string))
	}

	return nil
}

func clusterUpgradeWaitingForStateCompleted(ctx context.Context, client *golangsdk.ServiceClient,
	clusterID, taskID string, t time.Duration) error {
	transientErrors := 0
	stateConf := &retry.StateChangeConf{
		Pending: []string{"PENDING"},
		Target:  []string{"COMPLETED"},
		Refresh: func() (interface{}, string, error) {
			clusterUpgradeWaitingRespBody, err := getClusterUpgradeDetail(client, clusterID, taskID)
			if err != nil {
				if shouldRetryTransient(&transientErrors, "cluster upgrade", err) {
					return nil, "PENDING", nil
				}
				return nil, "ERROR", err
			}
			status := utils.PathSearch(`status.phase`, clusterUpgradeWaitingRespBody, "").(string)

			targetStatus := []string{
				"Success",
			}
			if utils.StrSliceContains(targetStatus, status) {
				return clusterUpgradeWaitingRespBody, "COMPLETED", nil
			}

			unexpectedStatus := []string{
				"Failed",
			}
			if utils.StrSliceContains(unexpectedStatus, status) {
				return clusterUpgradeWaitingRespBody, status,
					fmt.Errorf("CCE cluster upgrade failed: %s", collectUpgradeFailures(clusterUpgradeWaitingRespBody))
			}

			return clusterUpgradeWaitingRespBody, "PENDING", nil
		},
		Timeout:      t,
		Delay:        10 * time.Second,
		PollInterval: 10 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func getClusterUpgradeDetail(client *golangsdk.ServiceClient, clusterID, taskID string) (interface{}, error) {
	getUpgradeDetailHttpUrl := "api/v3/projects/{project_id}/clusters/{cluster_id}/operation/upgrade/tasks/{task_id}"

	getUpgradeDetailPath := client.Endpoint + getUpgradeDetailHttpUrl
	getUpgradeDetailPath = strings.ReplaceAll(getUpgradeDetailPath, "{project_id}", client.ProjectID)
	getUpgradeDetailPath = strings.ReplaceAll(getUpgradeDetailPath, "{cluster_id}", clusterID)
	getUpgradeDetailPath = strings.ReplaceAll(getUpgradeDetailPath, "{task_id}", taskID)

	getUpgradeDetailOpt := golangsdk.RequestOpts{
		KeepResponseBody: true,
	}
	getUpgradeDetailResp, err := client.Request("GET", getUpgradeDetailPath, &getUpgradeDetailOpt)
	if err != nil {
		return nil, err
	}

	return utils.FlattenResponse(getUpgradeDetailResp)
}

// findLatestUpgradeWorkflowByVersion returns the latest workflow that targets the specified version,
// no matter whether it has been finished or not.
func findLatestUpgradeWorkflowByVersion(workflows []*upgradeWorkflow, targetVersion string) *upgradeWorkflow {
	for i := len(workflows) - 1; i >= 0; i-- {
		if isVersionMatched(targetVersion, workflows[i].Spec.TargetVersion) {
			return workflows[i]
		}
	}
	return nil
}

func resourceClusterUpgradeRead(_ context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	cfg := meta.(*config.Config)
	client, err := cfg.CceV3Client(cfg.GetRegion(d))
	if err != nil {
		return diag.Errorf("error creating CCE v3 client: %s", err)
	}

	clusterID := d.Get("cluster_id").(string)
	workflowID := d.Get("workflow_id").(string)

	var workflow *upgradeWorkflow
	if workflowID != "" {
		workflow, err = getClusterUpgradeWorkflow(client, clusterID, workflowID)
		if err != nil {
			if utils.IsResourceNotFound(err) {
				// The cluster may still exist while the workflow history is cleaned up, the resource is
				// kept in the state so that the upgrade is not triggered again by a rebuild.
				log.Printf("[WARN] the upgrade workflow %s of the cluster %s is not found, the resource is kept in the state",
					workflowID, clusterID)
				return nil
			}
			return diag.Errorf("error querying the CCE cluster upgrade workflow %s: %s", workflowID, err)
		}
	} else {
		// The resource written by an older provider version only records the upgrade task ID, so the
		// workflow is resolved by the cluster and the target version instead.
		workflows, err := listClusterUpgradeWorkflows(client, clusterID)
		if err != nil {
			if utils.IsResourceNotFound(err) {
				log.Printf("[WARN] the CCE cluster %s no longer exists, the resource is removed from the state", clusterID)
				d.SetId("")
				return nil
			}
			return diag.Errorf("error querying the CCE cluster upgrade workflows: %s", err)
		}
		workflow = findLatestUpgradeWorkflowByVersion(workflows, d.Get("target_version").(string))
		if workflow == nil {
			log.Printf("[WARN] no upgrade workflow is found for the cluster %s, the resource is kept in the state",
				clusterID)
			return nil
		}
		workflowID = workflow.Metadata.UID
	}

	if err := d.Set("workflow_id", workflowID); err != nil {
		log.Printf("[WARN] error setting the workflow_id attribute: %s", err)
	}
	if err := d.Set("workflow_status", workflow.Status.Phase); err != nil {
		log.Printf("[WARN] error setting the workflow_status attribute: %s", err)
	}
	return nil
}

func resourceClusterUpgradeUpdate(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	return nil
}

func resourceClusterUpgradeDelete(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	errorMsg := "Deleting cluster upgrade resource is not supported. The cluster upgrade resource is only removed from the state."
	return diag.Diagnostics{
		diag.Diagnostic{
			Severity: diag.Warning,
			Summary:  errorMsg,
		},
	}
}
