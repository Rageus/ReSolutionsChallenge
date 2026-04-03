import * as cdk from 'aws-cdk-lib';
import {CfnOutput, RemovalPolicy} from 'aws-cdk-lib';
import {Construct} from 'constructs';
import * as lambda from 'aws-cdk-lib/aws-lambda';
import {FunctionUrlAuthType} from 'aws-cdk-lib/aws-lambda';
import * as path from "node:path";
import * as dynamodb from "aws-cdk-lib/aws-dynamodb";
import {Platform} from "aws-cdk-lib/aws-ecr-assets";
import {LogGroup, RetentionDays} from "aws-cdk-lib/aws-logs";


export class RageusJobRePartnersStack extends cdk.Stack {
    constructor(scope: Construct, id: string, props?: cdk.StackProps) {
        super(scope, id, props);
        
        const configTableProps: dynamodb.TableProps = {
            partitionKey: {name: "pk", type: dynamodb.AttributeType.STRING},
            tableName: "ConfigTable",
            billingMode: dynamodb.BillingMode.PAY_PER_REQUEST,
            removalPolicy:RemovalPolicy.DESTROY,
        };
        
        const configTable = new dynamodb.Table(this, "ConfigTable", configTableProps)

        const repoRoot = path.join(__dirname, '..', '..');
        const handlerLogGroup = new LogGroup(this, "HandlerLogs", {
            retention: RetentionDays.ONE_DAY,
            logGroupName: "HandlerLogs",
            removalPolicy: RemovalPolicy.DESTROY,
        });

        const handlerLambda = new lambda.DockerImageFunction(this, "HandlerLambda", {
            code: lambda.DockerImageCode.fromImageAsset(repoRoot, {
                file: 'Dockerfile.lambda',
                platform: Platform.LINUX_AMD64,
                exclude: ['cdk'], // Exclude backend/cdk (including nested cdk/cdk.out); Just a safety to prevent infinite recursion folder
            }),
            functionName: "HandlerLambda",
            loggingFormat: lambda.LoggingFormat.JSON,
            logGroup: handlerLogGroup
        });
        const handlerLambdaUrl = handlerLambda.addFunctionUrl({
            authType: FunctionUrlAuthType.NONE,
        })
        
        configTable.grantReadWriteData(handlerLambda)

        new CfnOutput(this, "HandlerLambdaUrl", { value: handlerLambdaUrl.url, })
    }
}
