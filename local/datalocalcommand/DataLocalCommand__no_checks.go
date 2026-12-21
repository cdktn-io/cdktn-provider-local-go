// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package datalocalcommand

// Building without runtime type checking enabled, so all the below just return nil

func (d *jsiiProxy_DataLocalCommand) validateAddDependsOnParameters(dependency cdktn.ITerraformDependable) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateInstanceFqnParameters(key interface{}) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (d *jsiiProxy_DataLocalCommand) validateRegisterProviderFeatureUsageParameters(feature cdktn.ProviderFeature) error {
	return nil
}

func validateDataLocalCommand_GenerateConfigForImportParameters(scope constructs.Construct, importToId *string, importFromId *string) error {
	return nil
}

func validateDataLocalCommand_IsConstructParameters(x interface{}) error {
	return nil
}

func validateDataLocalCommand_IsTerraformDataSourceParameters(x interface{}) error {
	return nil
}

func validateDataLocalCommand_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_DataLocalCommand) validateSetAllowNonZeroExitCodeParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_DataLocalCommand) validateSetArgumentsParameters(val *[]*string) error {
	return nil
}

func (j *jsiiProxy_DataLocalCommand) validateSetCommandParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_DataLocalCommand) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_DataLocalCommand) validateSetLifecycleParameters(val *cdktn.TerraformResourceLifecycle) error {
	return nil
}

func (j *jsiiProxy_DataLocalCommand) validateSetStdinParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_DataLocalCommand) validateSetWorkingDirectoryParameters(val *string) error {
	return nil
}

func validateNewDataLocalCommandParameters(scope constructs.Construct, id *string, config *DataLocalCommandConfig) error {
	return nil
}

